import { createApp } from "vue";
import * as Blockly from "blockly";
import * as msgZhHans from "blockly/msg/zh-hans";
import ElementPlus from "element-plus";
import zhCn from "element-plus/es/locale/lang/zh-cn";
import "element-plus/dist/index.css";
import "./style.css";
import App from "./App.vue";

// Blockly 界面文案（右键菜单、垃圾桶/缩放提示等）全部取自 Blockly.Msg，
// 官方简体中文包整体覆盖；菜单项在弹出时才解析 Msg，晚于此处赋值即可生效。
Object.assign(Blockly.Msg, msgZhHans);

// 全局中文 locale：否则 MessageBox 按钮是英文 Cancel/OK，违反「一切中文」约定。
createApp(App).use(ElementPlus, { locale: zhCn }).mount("#app");
