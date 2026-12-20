function parseResponse(res) {
    return res.json().catch(() => ({})).then(data => {
        if (!res.ok) {
            let message = data && data.error ? data.error : "请求失败 (" + res.status + ")"
            throw new Error(message)
        }
        return data
    })
}

export function listBooks(category, path) {
    let url = "/api/books?category=" + encodeURIComponent(category) + "&path=" + encodeURIComponent(path || "")
    return fetch(url).then(parseResponse)
}

export function getBookCategories() {
    return fetch("/api/books/categories").then(parseResponse)
}

export function bookFileUrl(category, path, download = false) {
    let url = "/api/books/file?category=" + encodeURIComponent(category) + "&path=" + encodeURIComponent(path || "")
    if (download) {
        url += "&download=1"
    }
    return url
}
