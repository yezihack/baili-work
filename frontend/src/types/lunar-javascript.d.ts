/** lunar-javascript 1.x 未随包发布类型声明；这里只声明本项目用到的方法。 */
declare module 'lunar-javascript' {
  export class Lunar {
    static fromDate(date: Date): Lunar
    /** 中文月名：正 / 二 / … / 十 / 十一 / 十二，闰月带「闰」前缀 */
    getMonthInChinese(): string
    /** 中文日名：初一 / 十五 / 廿九 / 三十 */
    getDayInChinese(): string
    /** 当日农历传统节日，非节日返回空数组 */
    getFestivals(): string[]
    /** 当日二十四节气，非节气日返回空串 */
    getJieQi(): string
  }
}
