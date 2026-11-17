import { createApp } from 'vue'
import './style.css'
import App from './App.vue'
import UGOSCore from "@ugreen-nas/core"

// 初始化所有 UGOS 模块（必须执行）
UGOSCore.init()

createApp(App).mount('#app')
