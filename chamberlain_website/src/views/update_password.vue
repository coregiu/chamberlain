<template>
  <div class="page form-shell">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">ACCOUNT · SECURITY</span>
        <h1 class="page-title">修改密码</h1>
        <p class="page-desc">定期更新账号密码可以降低凭证泄露风险。修改成功后需要重新登录。</p>
      </div>
    </header>

    <section class="panel form-panel">
      <div class="form-intro">
        <span class="form-icon"><i class="pi pi-key"></i></span>
        <div>
          <h2>重置账号密码</h2>
          <p>请先验证旧密码，再设置新的登录密码。</p>
        </div>
      </div>

      <label class="field">
        <span>用户名</span>
        <InputText type="text" v-model="username" placeholder="Username"/>
      </label>

      <label class="field">
        <span>旧密码</span>
        <InputText type="password" v-model="password" placeholder="Current password"/>
      </label>

      <label class="field">
        <span>新密码</span>
        <InputText type="password" v-model="newPassword" placeholder="New password"/>
      </label>

      <label class="field">
        <span>确认新密码</span>
        <InputText type="password" v-model="newPasswordVery" placeholder="Repeat new password"
                   @keyup.enter="doSetPassword()"/>
      </label>

      <Button class="auth-submit" label="确认修改" icon="pi pi-check" iconPos="right"
              @click="doSetPassword()" :disabled="disableBn"/>
      <p class="auth-foot">密码修改后，当前会话可能失效，请使用新密码重新登录。</p>
    </section>

    <Dialog v-model:visible="display" header="提示">{{message}}</Dialog>
  </div>
</template>

<script>
import {getUserByToken} from '../api/system_api'
import {resetPassword} from '../api/system_api'
export default {
  name: "reset_password",
  data() {
    return {
      username: "",
      password: "",
      newPassword: "",
      newPasswordVery: "",
      disableBn: false,
      display: false,
      message: ""
    }
  },
  async created() {
    let userInfo = await getUserByToken();
    this.username = userInfo.User.Username
  },
  methods: {
    async doSetPassword() {
      this.disableBn = true;
      if (this.newPassword !== this.newPasswordVery) {
        this.display = true;
        this.message = "两次密码输入不一致，请重新输入密码！";
        this.disableBn = false;
        return
      }
      let res = await resetPassword(this.username, this.password, this.newPassword);
      if ((typeof res == "string") && (res.indexOf("err:") === 0)) {
        this.display = true;
        this.message = "修改失败，请正确输入！";
      } else {
        this.display = true;
        this.message = "修改密码成功！";
        this.$router.push("/");
      }
      this.disableBn = false;
    }
  }
}
</script>
