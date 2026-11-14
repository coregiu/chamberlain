<template>
  <div class="auth-page">
    <section class="auth-card panel">
      <div class="auth-visual">
        <div class="auth-mark">
          <img src="../assets/coregiu-mark.png" alt="COREGIU"/>
        </div>
        <span class="eyebrow">SECURE ACCESS</span>
        <h1>欢迎回来</h1>
        <p>登录 Chamberlain 个人控制台，继续管理你的任务、收入与知识库。</p>
        <ul class="auth-points">
          <li><i class="pi pi-check-circle"></i><span>待办事务与工作便笺</span></li>
          <li><i class="pi pi-check-circle"></i><span>收入明细与年度分析</span></li>
          <li><i class="pi pi-check-circle"></i><span>账号与系统运行状态</span></li>
        </ul>
        <p class="auth-quote">火在水上未济，君子以慎辨物居方。</p>
      </div>

      <div class="auth-form">
        <div class="auth-form-head">
          <span class="eyebrow">SIGN IN</span>
          <h2>账号登录</h2>
          <p>请输入系统账号与密码以继续</p>
        </div>

        <label class="field">
          <span>用户名</span>
          <InputText type="text" v-model="username" placeholder="Username" autofocus
                     @keyup.enter="doLogin()"/>
        </label>

        <label class="field">
          <span>密码</span>
          <InputText type="password" v-model="password" placeholder="Password"
                     @keyup.enter="doLogin()"/>
        </label>

        <Button class="auth-submit" label="登 录" icon="pi pi-arrow-right" iconPos="right"
                @click="doLogin()" :disabled="disableBn"/>

        <p class="auth-foot">登录即表示你已阅读并同意内部使用规范。会话凭证将保存在本机浏览器中。</p>
      </div>
    </section>

    <Dialog v-model:visible="display" header="登录失败">{{message}}</Dialog>
  </div>
</template>

<script>
import {login} from '../api/system_api'
export default {
  name: "login",
  data() {
    return {
      username: "",
      password: "",
      disableBn: false,
      display: false,
      message: ""
    }
  },
  methods: {
    async doLogin() {
      this.disableBn = true;
      let res = await login(this.username, this.password);
      if ((typeof res == "string") && (res.indexOf("err:") === 0)) {
        this.display = true;
        this.message = "感谢抬爱，请正确输入用户名和密码！";
      } else {
        this.$token.methods.setChamberlainToken(res.TokenId, res.User.Role);
        this.$menu.methods.setMenuTop()
        this.$router.push("/");
      }
      this.disableBn = false;
    }
  }
}
</script>
