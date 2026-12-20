import {token} from "./token";

const UN_LOGIN_MENU = [
    {
        "name": "书籍学习",
        "icon": "pi pi-book",
        "url": "-",
        "subMenu": [
            {
                "name": "人生哲学",
                "icon": "pi pi-star",
                "url": "/philosophy"
            },
            {
                "name": "技术总结",
                "icon": "pi pi-file",
                "url": "/summary"
            }
        ]
    }, {
        "name": "照片浏览",
        "icon": "pi pi-images",
        "url": "/photos"
    }, {
        "name": "登录",
        "icon": "pi pi-sign-in",
        "url": "/login"
    }]

const USER_LOGIN_MENU = [
    {
        "name": "书籍学习",
        "icon": "pi pi-book",
        "url": "-",
        "subMenu": [
            {
                "name": "人生哲学",
                "icon": "pi pi-star",
                "url": "/philosophy"
            },
            {
                "name": "技术总结",
                "icon": "pi pi-file",
                "url": "/summary"
            }
        ]
    }, {
        "name": "照片浏览",
        "icon": "pi pi-images",
        "url": "/photos"
    }, {
        "name": "工作台",
        "icon": "pi pi-briefcase",
        "url": "/notebook"
    }, {
        "name": "个人信息",
        "icon": "pi pi-user",
        "url": "-",
        "subMenu": [
            {
                "name": "个人信息",
                "icon": "pi pi-id-card",
                "url": "/user_info"
            },
            {
                "name": "修改密码",
                "icon": "pi pi-key",
                "url": "/update_password"
            },
            {
                "name": "退出系统",
                "icon": "pi pi-sign-out",
                "url": "/logout"
            }
        ]
    }]

const ADMIN_LOGIN_MENU = [
    {
        "name": "书籍学习",
        "icon": "pi pi-book",
        "url": "-",
        "subMenu": [
            {
                "name": "人生哲学",
                "icon": "pi pi-star",
                "url": "/philosophy"
            },
            {
                "name": "技术总结",
                "icon": "pi pi-file",
                "url": "/summary"
            }
        ]
    }, {
        "name": "照片浏览",
        "icon": "pi pi-images",
        "url": "/photos"
    }, {
        "name": "工作台",
        "icon": "pi pi-briefcase",
        "url": "/notebook"
    }, {
        "name": "收入管理",
        "icon": "pi pi-chart-line",
        "url": "-",
        "subMenu": [
            {
                "name": "收入明细",
                "icon": "pi pi-list",
                "url": "/input_details"
            },
            {
                "name": "收入分析",
                "icon": "pi pi-chart-bar",
                "url": "/input_analysis"
            }
        ]
    }, {
        "name": "系统管理",
        "icon": "pi pi-cog",
        "url": "-",
        "subMenu": [
            {
                "name": "用户管理",
                "icon": "pi pi-users",
                "url": "/user_mgmt"
            },
            {
                "name": "操作日志",
                "icon": "pi pi-clock",
                "url": "/sys_log"
            },
            {
                "name": "系统统计",
                "icon": "pi pi-server",
                "url": "/sys_back"
            }
        ]
    }, {
        "name": "个人信息",
        "icon": "pi pi-user",
        "url": "-",
        "subMenu": [
            {
                "name": "个人信息",
                "icon": "pi pi-id-card",
                "url": "/user_info"
            },
            {
                "name": "修改密码",
                "icon": "pi pi-key",
                "url": "/update_password"
            },
            {
                "name": "退出系统",
                "icon": "pi pi-sign-out",
                "url": "/logout"
            }
        ]
    }]

export const menu = {
    methods: {
        getMenus() {
            let role = token.methods.getRole()
            if (role === "user") {
                return USER_LOGIN_MENU
            } else if (role === "admin") {
                return ADMIN_LOGIN_MENU
            } else {
                return UN_LOGIN_MENU
            }
        },
        createLink(menuItem) {
            let linkElement = document.createElement("a")
            linkElement.setAttribute("href", "#" + menuItem.url)
            linkElement.setAttribute("class", "nav-link")
            linkElement.setAttribute("title", menuItem.name)

            let iconElement = document.createElement("i")
            iconElement.setAttribute("class", "nav-icon " + (menuItem.icon || "pi pi-circle"))
            let textElement = document.createElement("span")
            textElement.innerText = menuItem.name

            linkElement.appendChild(iconElement)
            linkElement.appendChild(textElement)
            return linkElement
        },
        setMenuTop() {
            let topElement = document.getElementById("menuTop")
            if (!topElement) {
                return
            }
            while (topElement.lastChild) {
                topElement.removeChild(topElement.lastChild);
            }

            let menuList = this.getMenus()
            menuList.forEach((menuItem) => {
                let itemElement = document.createElement("div")
                if (menuItem.url !== "-") {
                    itemElement.setAttribute("class", "nav-item")
                    itemElement.appendChild(this.createLink(menuItem))
                } else {
                    itemElement.setAttribute("class", "nav-item nav-group")

                    let triggerElement = document.createElement("button")
                    triggerElement.setAttribute("type", "button")
                    triggerElement.setAttribute("class", "nav-label")
                    triggerElement.setAttribute("aria-haspopup", "true")

                    let groupIconElement = document.createElement("i")
                    groupIconElement.setAttribute("class", "nav-icon " + (menuItem.icon || "pi pi-circle"))
                    let labelElement = document.createElement("span")
                    labelElement.innerText = menuItem.name
                    let caretElement = document.createElement("i")
                    caretElement.setAttribute("class", "nav-caret pi pi-angle-down")
                    triggerElement.appendChild(groupIconElement)
                    triggerElement.appendChild(labelElement)
                    triggerElement.appendChild(caretElement)

                    triggerElement.addEventListener("click", (event) => {
                        event.stopPropagation()
                        let isOpen = itemElement.classList.contains("is-open")
                        topElement.querySelectorAll(".nav-group.is-open").forEach((groupElement) => {
                            if (groupElement !== itemElement) {
                                groupElement.classList.remove("is-open")
                            }
                        })
                        itemElement.classList.toggle("is-open", !isOpen)
                    })
                    itemElement.appendChild(triggerElement)

                    let dropdownElement = document.createElement("div")
                    dropdownElement.setAttribute("class", "nav-dropdown")
                    menuItem.subMenu.forEach((subMenuItem) => {
                        dropdownElement.appendChild(this.createLink(subMenuItem))
                    })
                    itemElement.appendChild(dropdownElement)
                }
                topElement.appendChild(itemElement)
            })

            topElement.querySelectorAll("a.nav-link").forEach((linkElement) => {
                linkElement.addEventListener("click", () => {
                    this.closeMenus()
                })
            })

            this.updateActiveMenu()

            if (!this.activeListenerBound) {
                window.addEventListener("hashchange", () => this.updateActiveMenu())
                this.activeListenerBound = true
            }

            if (!this.outsideListenerBound) {
                document.addEventListener("click", (event) => {
                    let target = event.target
                    if (!(target instanceof Element) || !target.closest(".nav-group")) {
                        document.querySelectorAll("#menuTop .nav-group.is-open").forEach((groupElement) => {
                            groupElement.classList.remove("is-open")
                        })
                    }
                })
                this.outsideListenerBound = true
            }
        },
        closeMenus() {
            let topElement = document.getElementById("menuTop")
            if (topElement) {
                topElement.classList.remove("is-open")
            }
            document.querySelectorAll(".nav-group.is-open").forEach((groupElement) => {
                groupElement.classList.remove("is-open")
            })
        },
        updateActiveMenu() {
            let currentHash = window.location.hash || "#/"
            let path = currentHash.split("?")[0]
            let hasActiveChild = false

            document.querySelectorAll("#menuTop a.nav-link").forEach((linkElement) => {
                let href = linkElement.getAttribute("href") || ""
                let isActive = href === path
                if (!isActive && href !== "#/" && path.indexOf(href + "/") === 0) {
                    isActive = true
                }
                linkElement.classList.toggle("is-active", isActive)
                if (isActive) {
                    hasActiveChild = true
                }
            })

            document.querySelectorAll("#menuTop .nav-group").forEach((groupElement) => {
                groupElement.classList.toggle("has-active", !!groupElement.querySelector("a.nav-link.is-active"))
            })

            if (hasActiveChild) {
                document.querySelectorAll("#menuTop .nav-group.is-open").forEach((groupElement) => {
                    groupElement.classList.remove("is-open")
                })
            }
        }
    }
}
