import { ClipboardSession } from './durable-object.js';

/**
 * ClipBridge Worker - Main Entry Point
 * 处理 HTTP/WebSocket 请求路由和鉴权
 */
export default {
    async fetch(request, env, ctx) {
        const url = new URL(request.url);

        // CORS 处理（可选，用于 Web 客户端）
        if (request.method === 'OPTIONS') {
            return handleCORS();
        }

        // Token 鉴权
        const authHeader = request.headers.get('Authorization');
        if (!authHeader || !authHeader.startsWith('Bearer ')) {
            return jsonResponse({ error: 'Unauthorized', code: 'MISSING_TOKEN' }, 401);
        }

        const token = authHeader.substring(7); // 移除 "Bearer " 前缀
        if (token !== env.AUTH_TOKEN) {
            return jsonResponse({ error: 'Unauthorized', code: 'INVALID_TOKEN' }, 401);
        }

        // 路由分发
        if (url.pathname === '/ws') {
            // WebSocket 连接
            return handleWebSocket(request, env);
        } else if (url.pathname === '/upload') {
            // 文件上传
            return handleUpload(request, env);
        } else if (url.pathname === '/clip') {
            // 剪贴板 HTTP 接口（iOS 使用）
            return handleClip(request, env);
        } else if (url.pathname.startsWith('/download/')) {
            // 文件下载
            return handleDownload(request, env);
        } else if (url.pathname === '/health') {
            // 健康检查
            return jsonResponse({ status: 'ok', timestamp: Date.now() });
        }

        return jsonResponse({ error: 'Not Found' }, 404);
    }
};

// 导出 Durable Object 类
export { ClipboardSession };

/**
 * 处理 WebSocket 连接
 */
async function handleWebSocket(request, env) {
    const url = new URL(request.url);
    const deviceId = url.searchParams.get('device_id');

    if (!deviceId) {
        return jsonResponse({ error: 'device_id query parameter required' }, 400);
    }

    // 获取 Durable Object 实例
    const id = env.CLIPBOARD_SESSION.idFromName('global-session');
    const stub = env.CLIPBOARD_SESSION.get(id);

    // 转发到 Durable Object
    return stub.fetch(request);
}

/**
 * 处理剪贴板 HTTP 接口（iOS 使用）
 */
async function handleClip(request, env) {
    const id = env.CLIPBOARD_SESSION.idFromName('global-session');
    const stub = env.CLIPBOARD_SESSION.get(id);
    return stub.fetch(request);
}

/**
 * 处理文件上传
 */
async function handleUpload(request, env) {
    if (request.method !== 'POST') {
        return jsonResponse({ error: 'Method Not Allowed' }, 405);
    }

    try {
        const formData = await request.formData();
        const file = formData.get('file');

        if (!file) {
            return jsonResponse({ error: 'No file uploaded', code: 'MISSING_FILE' }, 400);
        }

        // 检查文件大小（100MB 限制）
        const maxSize = 100 * 1024 * 1024; // 100MB
        if (file.size > maxSize) {
            return jsonResponse({
                error: 'File too large',
                code: 'FILE_TOO_LARGE',
                message: '文件大小超过100MB限制'
            }, 413);
        }

        // 生成唯一文件名
        const fileId = crypto.randomUUID();
        const extension = getFileExtension(file.name);
        const fileName = `${fileId}${extension ? '.' + extension : ''}`;

        // 上传到 R2
        await env.R2_BUCKET.put(fileName, file.stream(), {
            customMetadata: {
                originalName: file.name,
                uploadTime: Date.now().toString(),
                contentType: file.type || 'application/octet-stream'
            }
        });

        // 返回下载 URL
        const downloadUrl = `${new URL(request.url).origin}/download/${fileName}`;
        const expiresAt = Date.now() + 24 * 3600 * 1000; // 24小时后过期

        return jsonResponse({
            url: downloadUrl,
            expires_at: expiresAt,
            size: file.size,
            name: file.name
        });

    } catch (err) {
        console.error('Upload error:', err);
        return jsonResponse({
            error: 'Upload failed',
            code: 'UPLOAD_FAILED',
            message: err.message
        }, 500);
    }
}

/**
 * 处理文件下载
 */
async function handleDownload(request, env) {
    const url = new URL(request.url);
    const fileName = url.pathname.split('/').pop();

    if (!fileName) {
        return jsonResponse({ error: 'Filename required' }, 400);
    }

    try {
        const object = await env.R2_BUCKET.get(fileName);

        if (!object) {
            return jsonResponse({
                error: 'File not found or expired',
                code: 'FILE_NOT_FOUND',
                message: '文件不存在或已过期（超过24小时）'
            }, 404);
        }

        // 返回文件
        const headers = new Headers();
        headers.set('Content-Type', object.customMetadata?.contentType || 'application/octet-stream');
        headers.set('Content-Disposition', `attachment; filename="${object.customMetadata?.originalName || fileName}"`);
        headers.set('Cache-Control', 'public, max-age=3600');

        return new Response(object.body, { headers });

    } catch (err) {
        console.error('Download error:', err);
        return jsonResponse({
            error: 'Download failed',
            code: 'DOWNLOAD_FAILED',
            message: err.message
        }, 500);
    }
}

/**
 * CORS 处理
 */
function handleCORS() {
    return new Response(null, {
        headers: {
            'Access-Control-Allow-Origin': '*',
            'Access-Control-Allow-Methods': 'GET, POST, OPTIONS',
            'Access-Control-Allow-Headers': 'Authorization, Content-Type',
            'Access-Control-Max-Age': '86400'
        }
    });
}

/**
 * 工具函数：返回 JSON 响应
 */
function jsonResponse(data, status = 200) {
    return new Response(JSON.stringify(data), {
        status,
        headers: {
            'Content-Type': 'application/json',
            'Access-Control-Allow-Origin': '*'
        }
    });
}

/**
 * 工具函数：获取文件扩展名
 */
function getFileExtension(filename) {
    const parts = filename.split('.');
    return parts.length > 1 ? parts.pop() : '';
}
