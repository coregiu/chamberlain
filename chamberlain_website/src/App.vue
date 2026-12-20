<template>
  <div class="view">
    <div class="grid-bg"></div>
    <div class="ambient ambient-a"></div>
    <div class="ambient ambient-b"></div>

    <header class="topbar">
      <a href="#/" class="brand" title="返回首页" @click="closeMenu">
        <span class="brand-mark">
          <img src="./assets/coregiu-mark.png" alt="COREGIU"/>
        </span>
        <span class="brand-copy">
          <h1>CHAMBERLAIN <span></span></h1>
          <p>COREGIU · 记录 · 工作 · 财务</p>
        </span>
      </a>

      <button id="menuToggle" class="menu-toggle" type="button" aria-label="打开导航菜单"
              :aria-expanded="String(menuOpen)" @click="toggleMenu">
        <i :class="menuOpen ? 'pi pi-times' : 'pi pi-bars'"></i>
      </button>

      <nav id="menuTop" class="topbar-nav" :class="{'is-open': menuOpen}" aria-label="主导航"></nav>

      <div class="topbar-status">
        <span class="status-pill" :class="roleClass">
          <span class="dot"></span>{{ roleLabel }}
        </span>
        <Clock/>
      </div>
    </header>

    <main id="content">
      <router-view/>
    </main>

    <footer id="foot">
      <span>©2021–2027 COREGIU · CHAMBERLAIN</span>
      <span>火在水上未济，君子以慎辨物居方。</span>
      <a href="https://github.com/coregiu" target="_blank" rel="noopener">github.com/coregiu</a>
    </footer>
  </div>
</template>

<script>
  import Clock from "./components/Clock.vue"

  export default {
    name: "ChamberlainApp",
    components: {
      Clock
    },
    data() {
      return {
        menuOpen: false,
        role: ""
      }
    },
    computed: {
      roleLabel() {
        if (this.role === "admin") {
          return "管理员 · ADMIN"
        }
        if (this.role === "user") {
          return "用户 · USER"
        }
        return "访客 · GUEST"
      },
      roleClass() {
        return this.role ? "status-ok" : "status-unknown"
      }
    },
    watch: {
      $route() {
        this.syncRole()
        this.closeMenu()
        this.$menu.methods.updateActiveMenu()
      }
    },
    created() {
      this.syncRole()
      this.showMenu()
    },
    mounted() {
      // Render the navigation from the cached role immediately; token validation
      // below may take a moment and will rebuild the menu once it completes.
      this.$menu.methods.setMenuTop()
      window.addEventListener("resize", this.onResize)
      document.addEventListener("click", this.onDocumentClick)
    },
    beforeUnmount() {
      window.removeEventListener("resize", this.onResize)
      document.removeEventListener("click", this.onDocumentClick)
    },
    methods: {
      async showMenu() {
        const publicPaths = ["/login", "/photos", "/philosophy", "/summary"]
        let tokenValid = await this.$token.methods.checkChamberlainToken()
        if (!tokenValid) {
          this.$token.methods.clearChamberlainToken()
          if (publicPaths.indexOf(this.$route.path) === -1) {
            this.$router.push("/login")
          }
        }
        this.$menu.methods.setMenuTop()
        this.syncRole()
      },
      syncRole() {
        this.role = this.$token.methods.getRole() || ""
      },
      toggleMenu() {
        this.menuOpen = !this.menuOpen
      },
      closeMenu() {
        this.menuOpen = false
      },
      onResize() {
        if (window.innerWidth > 1020) {
          this.menuOpen = false
        }
      },
      onDocumentClick(event) {
        if (!this.menuOpen) {
          return
        }
        let topbar = this.$el.querySelector(".topbar")
        if (topbar && !topbar.contains(event.target)) {
          this.closeMenu()
        }
      }
    }
  }
</script>
