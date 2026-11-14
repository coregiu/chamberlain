<template>
  <div class="page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">ACCOUNT · PROFILE</span>
        <h1 class="page-title">个人信息</h1>
        <p class="page-desc">当前登录账号的身份、角色与会话凭证信息。</p>
      </div>
      <div class="page-actions">
        <span class="status-pill" :class="username ? 'status-ok' : 'status-unknown'">
          <span class="dot"></span>{{ username ? "会话有效" : "等待认证" }}
        </span>
      </div>
    </header>

    <div class="profile-grid">
      <section class="panel profile-card">
        <div class="avatar-ring">{{ initial }}</div>
        <h2>{{ username || "——" }}</h2>
        <span class="badge" :class="role === 'admin' ? 'badge-cyan' : 'badge-muted'">
          {{ role === "admin" ? "管理员" : (role === "user" ? "普通用户" : "访客") }}
        </span>
        <p class="profile-org">COREGIU · CHAMBERLAIN</p>
        <div class="profile-session">
          <span class="led status-ok"></span>
          <span>{{ username ? "已认证会话" : "等待身份信息" }}</span>
        </div>
      </section>

      <section class="panel">
        <div class="panel-head">
          <div>
            <span class="eyebrow">ACCOUNT DETAIL</span>
            <h2>账号信息</h2>
          </div>
          <span class="panel-meta"><i class="pi pi-shield"></i> SECURE TOKEN</span>
        </div>

        <div class="detail-list">
          <div class="detail-row">
            <span class="detail-icon"><i class="pi pi-user"></i></span>
            <div class="detail-body">
              <span class="detail-label">用户名</span>
              <span class="detail-value">{{ username || "——" }}</span>
            </div>
          </div>

          <div class="detail-row">
            <span class="detail-icon"><i class="pi pi-id-card"></i></span>
            <div class="detail-body">
              <span class="detail-label">角色</span>
              <span class="detail-value">{{ role || "——" }}</span>
            </div>
          </div>

          <div class="detail-row">
            <span class="detail-icon"><i class="pi pi-key"></i></span>
            <div class="detail-body">
              <span class="detail-label">Token</span>
              <span class="detail-value mono">{{ token || "——" }}</span>
            </div>
          </div>

          <div class="detail-row">
            <span class="detail-icon"><i class="pi pi-clock"></i></span>
            <div class="detail-body">
              <span class="detail-label">Token 过期时间</span>
              <span class="detail-value mono">{{ tokenExpire || "——" }}</span>
            </div>
          </div>
        </div>
      </section>
    </div>

    <section class="panel security-panel">
      <div class="panel-head">
        <div>
          <span class="eyebrow">SECURITY</span>
          <h2>账号安全</h2>
        </div>
        <span class="panel-meta">RECOMMENDED</span>
      </div>
      <div class="security-grid">
        <div class="security-item">
          <span class="security-icon"><i class="pi pi-shield"></i></span>
          <div>
            <strong>定期更换密码</strong>
            <p>建议每 90 天更新一次登录密码。</p>
          </div>
        </div>
        <div class="security-item">
          <span class="security-icon"><i class="pi pi-desktop"></i></span>
          <div>
            <strong>妥善保管会话</strong>
            <p>避免在公共设备上保留登录状态。</p>
          </div>
        </div>
        <div class="security-item">
          <span class="security-icon"><i class="pi pi-clock"></i></span>
          <div>
            <strong>关注 Token 有效期</strong>
            <p>会话过期后需要重新登录系统。</p>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script>
import {getUserByToken} from "../api/system_api";

export default {
  name: "user_info",
  data() {
    return {
      username: "",
      role: "",
      token: "",
      tokenExpire: ""
    }
  },
  computed: {
    initial() {
      let name = this.username || "C"
      return name.charAt(0).toUpperCase()
    }
  },
  async created() {
    let userInfo = await getUserByToken();
    this.username = userInfo.User.Username
    this.role = userInfo.User.Role
    this.token = userInfo.TokenId
    this.tokenExpire = userInfo.ExpireTime
  }
}
</script>

<style scoped>
.security-panel {
  overflow: hidden;
}

.security-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1px;
  background: rgba(125, 211, 252, 0.08);
}

.security-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 18px 20px;
  background: rgba(7, 17, 30, 0.72);
}

.security-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex: none;
  border: 1px solid rgba(34, 211, 238, 0.18);
  border-radius: 10px;
  background: rgba(34, 211, 238, 0.06);
  color: var(--cyan);
  font-size: 0.82rem;
}

.security-item strong {
  display: block;
  color: #dceeff;
  font-size: 12px;
  font-weight: 700;
}

.security-item p {
  margin: 4px 0 0;
  color: var(--muted);
  font-size: 11px;
  line-height: 1.6;
}

@media (max-width: 820px) {
  .security-grid {
    grid-template-columns: 1fr;
  }
}
</style>
