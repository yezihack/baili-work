/** lunar-javascript 1.x 未随包发布类型声明；这里只声明本项目用到的方法。 */
declare module 'lunar-javascript' {
  export class Solar {
    static fromYmd(year: number, month: number, day: number): Solar
    getYear(): number
    getMonth(): number
    getDay(): number
    getLunar(): Lunar
  }

  export class LunarMonth {
    getYear(): number
    getMonth(): number
    getDayCount(): number
    isLeap(): boolean
  }

  export class LunarYear {
    static fromYear(lunarYear: number): LunarYear
    getYear(): number
    getLeapMonth(): number
    getMonth(lunarMonth: number): LunarMonth | null
  }

  export class Lunar {
    static fromDate(date: Date): Lunar
    static fromYmd(lunarYear: number, lunarMonth: number, lunarDay: number): Lunar
    getYear(): number
    /** 1..12 为平月，-1..-12 为闰月 */
    getMonth(): number
    getDay(): number
    getYearInChinese(): string
    /** 中文月名：正 / 二 / … / 十 / 冬 / 腊，闰月带「闰」前缀 */
    getMonthInChinese(): string
    /** 中文日名：初一 / 十五 / 廿九 / 三十 */
    getDayInChinese(): string
    getSolar(): Solar
    /** 当日农历传统节日，非节日返回空数组 */
    getFestivals(): string[]
    /** 当日二十四节气，非节气日返回空串 */
    getJieQi(): string
  }
}
