import type { App, Component } from 'vue'
import {
  ElAlert,
  ElButton,
  ElCard,
  ElCheckbox,
  ElCheckboxGroup,
  ElCollapseTransition,
  ElConfigProvider,
  ElDatePicker,
  ElDialog,
  ElDrawer,
  ElEmpty,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElInputNumber,
  ElLoading,
  ElOption,
  ElPagination,
  ElPopconfirm,
  ElPopover,
  ElProgress,
  ElRadioButton,
  ElRadioGroup,
  ElSelect,
  ElSkeleton,
  ElSlider,
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
  ElTooltip,
} from 'element-plus'

// 按需样式：仅加载本项目实际使用的组件 CSS，替代全量 element-plus/dist/index.css
import 'element-plus/es/components/base/style/css'
import 'element-plus/es/components/alert/style/css'
import 'element-plus/es/components/button/style/css'
import 'element-plus/es/components/card/style/css'
import 'element-plus/es/components/checkbox/style/css'
import 'element-plus/es/components/checkbox-group/style/css'
import 'element-plus/es/components/collapse-transition/style/css'
import 'element-plus/es/components/date-picker/style/css'
import 'element-plus/es/components/dialog/style/css'
import 'element-plus/es/components/drawer/style/css'
import 'element-plus/es/components/empty/style/css'
import 'element-plus/es/components/form/style/css'
import 'element-plus/es/components/form-item/style/css'
import 'element-plus/es/components/icon/style/css'
import 'element-plus/es/components/input/style/css'
import 'element-plus/es/components/input-number/style/css'
import 'element-plus/es/components/loading/style/css'
import 'element-plus/es/components/message/style/css'
import 'element-plus/es/components/message-box/style/css'
import 'element-plus/es/components/notification/style/css'
import 'element-plus/es/components/option/style/css'
import 'element-plus/es/components/pagination/style/css'
import 'element-plus/es/components/popconfirm/style/css'
import 'element-plus/es/components/popover/style/css'
import 'element-plus/es/components/progress/style/css'
import 'element-plus/es/components/radio-button/style/css'
import 'element-plus/es/components/radio-group/style/css'
import 'element-plus/es/components/select/style/css'
import 'element-plus/es/components/skeleton/style/css'
import 'element-plus/es/components/slider/style/css'
import 'element-plus/es/components/switch/style/css'
import 'element-plus/es/components/table/style/css'
import 'element-plus/es/components/table-column/style/css'
import 'element-plus/es/components/tag/style/css'
import 'element-plus/es/components/tooltip/style/css'
import 'element-plus/theme-chalk/dark/css-vars.css'

// 仅按需注册全站模板及后端导航树引用的图标（替代 import * as ElementPlusIconsVue ~300 全量注册）
import {
  AlarmClock,
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Bell,
  Box,
  Calendar,
  Check,
  CircleClose,
  Clock,
  Close,
  Coffee,
  Collection,
  Compass,
  Connection,
  CopyDocument,
  Cpu,
  DArrowLeft,
  DArrowRight,
  DataAnalysis,
  DataLine,
  Delete,
  DeleteFilled,
  Document,
  DocumentAdd,
  Download,
  EditPen,
  Expand,
  Files,
  Fold,
  Folder,
  FolderOpened,
  Food,
  Grid,
  Headset,
  Histogram,
  InfoFilled,
  Lightning,
  Link,
  List,
  Loading,
  Lock,
  MagicStick,
  Memo,
  Minus,
  Monitor,
  Moon,
  Mute,
  Notebook,
  Odometer,
  Picture,
  Platform,
  Plus,
  Postcard,
  Present,
  Rank,
  Reading,
  Refresh,
  RefreshLeft,
  RefreshRight,
  Search,
  Select,
  Setting,
  Sort,
  SortDown,
  SortUp,
  Star,
  StarFilled,
  SuccessFilled,
  Sunny,
  SwitchButton,
  Tickets,
  Timer,
  Tools,
  TopRight,
  TrendCharts,
  Trophy,
  Unlock,
  VideoPause,
  VideoPlay,
  View,
  Wallet,
  WarningFilled,
} from '@element-plus/icons-vue'

const USED_COMPONENTS: [string, Component][] = [
  ['ElAlert', ElAlert],
  ['ElButton', ElButton],
  ['ElCard', ElCard],
  ['ElCheckbox', ElCheckbox],
  ['ElCheckboxGroup', ElCheckboxGroup],
  ['ElCollapseTransition', ElCollapseTransition],
  ['ElConfigProvider', ElConfigProvider],
  ['ElDatePicker', ElDatePicker],
  ['ElDialog', ElDialog],
  ['ElDrawer', ElDrawer],
  ['ElEmpty', ElEmpty],
  ['ElForm', ElForm],
  ['ElFormItem', ElFormItem],
  ['ElIcon', ElIcon],
  ['ElInput', ElInput],
  ['ElInputNumber', ElInputNumber],
  ['ElOption', ElOption],
  ['ElPagination', ElPagination],
  ['ElPopconfirm', ElPopconfirm],
  ['ElPopover', ElPopover],
  ['ElProgress', ElProgress],
  ['ElRadioButton', ElRadioButton],
  ['ElRadioGroup', ElRadioGroup],
  ['ElSelect', ElSelect],
  ['ElSkeleton', ElSkeleton],
  ['ElSlider', ElSlider],
  ['ElSwitch', ElSwitch],
  ['ElTable', ElTable],
  ['ElTableColumn', ElTableColumn],
  ['ElTag', ElTag],
  ['ElTooltip', ElTooltip],
]

const USED_ICONS: Record<string, Component> = {
  AlarmClock,
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Bell,
  Box,
  Calendar,
  Check,
  CircleClose,
  Clock,
  Close,
  Coffee,
  Collection,
  Compass,
  Connection,
  CopyDocument,
  Cpu,
  DArrowLeft,
  DArrowRight,
  DataAnalysis,
  DataLine,
  Delete,
  DeleteFilled,
  Document,
  DocumentAdd,
  Download,
  EditPen,
  Expand,
  Files,
  Fold,
  Folder,
  FolderOpened,
  Food,
  Grid,
  Headset,
  Histogram,
  InfoFilled,
  Lightning,
  Link,
  List,
  Loading,
  Lock,
  MagicStick,
  Memo,
  Minus,
  Monitor,
  Moon,
  Mute,
  Notebook,
  Odometer,
  Picture,
  Platform,
  Plus,
  Postcard,
  Present,
  Rank,
  Reading,
  Refresh,
  RefreshLeft,
  RefreshRight,
  Search,
  Select,
  Setting,
  Sort,
  SortDown,
  SortUp,
  Star,
  StarFilled,
  SuccessFilled,
  Sunny,
  SwitchButton,
  Tickets,
  Timer,
  Tools,
  TopRight,
  TrendCharts,
  Trophy,
  Unlock,
  VideoPause,
  VideoPlay,
  View,
  Wallet,
  WarningFilled,
}

export function registerElementPlus(app: App): void {
  for (const [name, comp] of USED_COMPONENTS) {
    app.component(name, comp)
  }
  app.directive('loading', ElLoading.directive)
  for (const [name, icon] of Object.entries(USED_ICONS)) {
    app.component(name, icon)
  }
}
