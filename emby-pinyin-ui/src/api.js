// 统一封装前端与 Go API 的 JSON 通信，并把后端错误转换成可显示的异常。
const request = async (url, method = 'GET', body) => {
    const response = await fetch(url, {
        method,
        headers: body === undefined ? {} : {'Content-Type': 'application/json'},
        body: body === undefined ? undefined : JSON.stringify(body),
    })
    const result = await response.json().catch(() => ({message: '服务器返回了无效响应'}))
    if (!response.ok || typeof result.code !== 'number' || result.code < 200 || result.code >= 300) {
        throw new Error(result.message || `请求失败（${response.status}）`)
    }
    return result
}

const get = (url) => request(url)
const post = (url, body) => request(url, 'POST', body)
const del = (url) => request(url, 'DELETE')

export default {get, post, del}
