function parseResponse(res) {
    return res.json().catch(() => ({})).then(data => {
        if (!res.ok) {
            let message = data && data.error ? data.error : "请求失败 (" + res.status + ")"
            throw new Error(message)
        }
        return data
    })
}

export function listPhotos(path, page, pageSize, kind, keyword) {
    let params = new URLSearchParams()
    params.set("path", path || "")
    params.set("page", String(page || 1))
    params.set("pageSize", String(pageSize || 60))
    params.set("kind", kind || "all")
    if (keyword && keyword.trim()) {
        params.set("q", keyword.trim())
    }
    return fetch("/api/photos?" + params.toString()).then(parseResponse)
}

export function photoThumbnailUrl(path, size) {
    let url = "/api/photos/thumbnail?path=" + encodeURIComponent(path || "")
    if (size) {
        url += "&size=" + encodeURIComponent(size)
    }
    return url
}

export function photoFileUrl(path, download = false) {
    let url = "/api/photos/file?path=" + encodeURIComponent(path || "")
    if (download) {
        url += "&download=1"
    }
    return url
}
