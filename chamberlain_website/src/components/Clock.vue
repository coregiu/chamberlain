<template>
  <span class="clock">{{ clock }}</span>
</template>

<script>
export default {
  name: "ConsoleClock",
  data() {
    return {
      clock: "--:--:--"
    }
  },
  mounted() {
    this.tick()
    this.timer = setInterval(this.tick, 1000)
  },
  beforeUnmount() {
    clearInterval(this.timer)
  },
  methods: {
    tick() {
      let now = new Date()
      let pad = (value) => String(value).padStart(2, "0")
      this.clock = pad(now.getHours()) + ":" + pad(now.getMinutes()) + ":" + pad(now.getSeconds())
    }
  }
}
</script>
