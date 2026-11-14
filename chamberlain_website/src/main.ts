import {createApp} from 'vue'
import router from './router'
import App from './App.vue'
import {token} from './components/token'
import {menu} from './components/menu'

import PrimeVue from 'primevue/config'
import 'primeicons/primeicons.css'
import 'primevue/resources/themes/saga-blue/theme.css'
import 'primevue/resources/primevue.min.css'
// Load the custom theme after PrimeVue so the dark console skin wins.
import './index.scss'
// @ts-ignore
import ToastService from 'primevue/toastservice'
import {ajax} from './api/ajax'
import Checkbox from "primevue/checkbox";
import Chart from 'primevue/chart';
import InputText from 'primevue/inputtext';
import Timeline from "primevue/timeline";
import MultiSelect from "primevue/multiselect";
import Button from "primevue/button";
import Dropdown from "primevue/dropdown";
import Chips from "primevue/chips";
import Dialog from "primevue/dialog";
import Toast from "primevue/toast";
import InputSwitch from "primevue/inputswitch";
import ListBox from "primevue/listbox";
import FieldSet from "primevue/fieldset";
import Card from "primevue/card";
import DataView from "primevue/dataview";
import Avatar from "primevue/avatar";
import AutoComplete from "primevue/autocomplete";
import Tree from "primevue/tree";
import FileUpload from "primevue/fileupload";
import Toolbar from "primevue/toolbar";
import DataTable from "primevue/datatable";
import Column from 'primevue/column';
import ColumnGroup from 'primevue/columngroup';
import RadioButton from 'primevue/radiobutton';
import Calendar from 'primevue/calendar';
import Textarea from 'primevue/textarea';
import Editor from 'primevue/editor';
import ContextMenu from 'primevue/contextmenu';

const PRIMEVUE_LOCALE = {
    firstDayOfWeek: 1,
    dayNames: ["星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"],
    dayNamesShort: ["周日", "周一", "周二", "周三", "周四", "周五", "周六"],
    dayNamesMin: ["日", "一", "二", "三", "四", "五", "六"],
    monthNames: ["一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"],
    monthNamesShort: ["1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"],
    today: "今天",
    clear: "清除",
    weekHeader: "周",
    chooseDate: "选择日期",
    chooseMonth: "选择月份",
    chooseYear: "选择年份",
    prevMonth: "上个月",
    nextMonth: "下个月",
    prevYear: "上一年",
    nextYear: "下一年",
    dateFormat: "yy-mm-dd"
}

const app = createApp(App);
app.use(router);
app.use(ToastService);
app.use(PrimeVue, {locale: PRIMEVUE_LOCALE});

app.component("Checkbox", Checkbox);
app.component("Chart", Chart);
app.component("MultiSelect", MultiSelect);
app.component("InputText", InputText);
app.component("Button", Button);
app.component("Timeline", Timeline);
app.component("Card", Card);
app.component("FieldSet", FieldSet);
app.component("ListBox", ListBox);
app.component("InputSwitch", InputSwitch);
app.component("Toast", Toast);
app.component("Dialog", Dialog);
app.component("Chips", Chips);
app.component("DataView", DataView);
app.component("Avatar", Avatar);
app.component("AutoComplete", AutoComplete);
app.component("Tree", Tree);
app.component("FileUpload", FileUpload);
app.component("Toolbar", Toolbar);
app.component("DataTable", DataTable);
app.component("ColumnGroup", ColumnGroup);
app.component("Column", Column);
app.component("RadioButton", RadioButton);
app.component("Calendar", Calendar);
app.component("Textarea", Textarea);
app.component("Dropdown", Dropdown);
app.component("Editor", Editor);
app.component("ContextMenu", ContextMenu);

app.config.globalProperties.$axios = ajax;
app.config.globalProperties.$token = token;
app.config.globalProperties.$menu = menu;
app.config.globalProperties.$router = router;
app.mount('#app');