// 和后端 service/baby.go 算法 100% 一致：生肖按农历春节边界（2010-2040 硬编码）、星座按公历 MMDD 起始边界
const SPRING_FESTIVAL_TABLE: Array<{ year: number; date: string }> = [
  { year: 2010, date: '2010-02-14' },
  { year: 2011, date: '2011-02-03' },
  { year: 2012, date: '2012-01-23' },
  { year: 2013, date: '2013-02-10' },
  { year: 2014, date: '2014-01-31' },
  { year: 2015, date: '2015-02-19' },
  { year: 2016, date: '2016-02-08' },
  { year: 2017, date: '2017-01-28' },
  { year: 2018, date: '2018-02-16' },
  { year: 2019, date: '2019-02-05' },
  { year: 2020, date: '2020-01-25' },
  { year: 2021, date: '2021-02-12' },
  { year: 2022, date: '2022-02-01' },
  { year: 2023, date: '2023-01-22' },
  { year: 2024, date: '2024-02-10' },
  { year: 2025, date: '2025-01-29' },
  { year: 2026, date: '2026-02-17' },
  { year: 2027, date: '2027-02-06' },
  { year: 2028, date: '2028-01-26' },
  { year: 2029, date: '2029-02-13' },
  { year: 2030, date: '2030-02-03' },
  { year: 2031, date: '2031-01-23' },
  { year: 2032, date: '2032-02-11' },
  { year: 2033, date: '2033-01-31' },
  { year: 2034, date: '2034-02-19' },
  { year: 2035, date: '2035-02-08' },
  { year: 2036, date: '2036-01-28' },
  { year: 2037, date: '2037-02-15' },
  { year: 2038, date: '2038-02-04' },
  { year: 2039, date: '2039-01-24' },
  { year: 2040, date: '2040-02-12' },
]

const ZODIAC_CYCLE = ['鼠', '牛', '虎', '兔', '龙', '蛇', '马', '羊', '猴', '鸡', '狗', '猪']

const DATE_REGEX = /^\d{4}-\d{2}-\d{2}$/

export type BirthTimeStatus = 'born' | 'unborn'

export type AgeTextResult = {
  status: BirthTimeStatus
  text: string
  daysUntilBirth?: number
  monthsUntilBirth?: number
  yearsUntilBirth?: number
}

function parseDate(s: string): Date {
  if (!DATE_REGEX.test(s)) {
    throw new Error('invalid date format, expect YYYY-MM-DD')
  }
  return new Date(`${s}T00:00:00`)
}

export function calcZodiac(birthDateStr: string): string {
  const birth = parseDate(birthDateStr)
  const by = birth.getFullYear()

  let sfYear = by
  let sfDateStr = ''
  let found = false
  for (const e of SPRING_FESTIVAL_TABLE) {
    if (e.year === by) {
      sfYear = e.year
      sfDateStr = e.date
      found = true
      break
    }
  }
  if (!found) {
    if (by < SPRING_FESTIVAL_TABLE[0].year) {
      sfYear = SPRING_FESTIVAL_TABLE[0].year
      sfDateStr = SPRING_FESTIVAL_TABLE[0].date
    } else {
      const last = SPRING_FESTIVAL_TABLE[SPRING_FESTIVAL_TABLE.length - 1]
      sfYear = last.year
      sfDateStr = last.date
    }
  }
  const sfDate = parseDate(sfDateStr)

  let zodiacBaseYear = sfYear
  if (birth.getTime() < sfDate.getTime()) {
    zodiacBaseYear = sfYear - 1
  }

  let offset = (zodiacBaseYear - 1900) % 12
  if (offset < 0) offset += 12
  return ZODIAC_CYCLE[offset]
}

type ConstellationEntry = { name: string; start: number }

const CONSTELLATION_TABLE: ConstellationEntry[] = [
  { name: '摩羯座', start: 101 },
  { name: '水瓶座', start: 120 },
  { name: '双鱼座', start: 219 },
  { name: '白羊座', start: 321 },
  { name: '金牛座', start: 420 },
  { name: '双子座', start: 521 },
  { name: '巨蟹座', start: 622 },
  { name: '狮子座', start: 723 },
  { name: '处女座', start: 823 },
  { name: '天秤座', start: 923 },
  { name: '天蝎座', start: 1024 },
  { name: '射手座', start: 1123 },
  { name: '摩羯座', start: 1222 },
]

export function calcConstellation(birthDateStr: string): string {
  const birth = parseDate(birthDateStr)
  const md = (birth.getMonth() + 1) * 100 + birth.getDate()
  let result = ''
  for (const c of CONSTELLATION_TABLE) {
    if (md >= c.start) {
      result = c.name
    }
  }
  if (!result) throw new Error('constellation calc failed')
  return result
}

export function calcAgeDetail(birthDateStr: string, nowMs: number = Date.now()): AgeTextResult {
  const birth = parseDate(birthDateStr)
  const now = new Date(nowMs)

  if (birth.getTime() > now.getTime()) {
    let years = birth.getFullYear() - now.getFullYear()
    let months = birth.getMonth() - now.getMonth()
    let days = birth.getDate() - now.getDate()

    if (days < 0) {
      months -= 1
      const prevMonth = new Date(birth.getFullYear(), birth.getMonth(), 0)
      days += prevMonth.getDate()
    }
    if (months < 0) {
      years -= 1
      months += 12
    }

    const totalDays = Math.max(1, Math.ceil((birth.getTime() - now.getTime()) / 86400000))
    const parts: string[] = []
    if (years > 0) parts.push(`${years}年`)
    if (months > 0) parts.push(`${months}个月`)
    if (days > 0 || parts.length === 0) parts.push(`${days}天`)
    return {
      status: 'unborn',
      text: `还有${parts.join('')}就出生啦`,
      daysUntilBirth: totalDays,
      monthsUntilBirth: years * 12 + months,
      yearsUntilBirth: years,
    }
  }

  let years = now.getFullYear() - birth.getFullYear()
  let months = now.getMonth() - birth.getMonth()
  let days = now.getDate() - birth.getDate()

  if (days < 0) {
    months -= 1
    const prevMonth = new Date(now.getFullYear(), now.getMonth(), 0)
    days += prevMonth.getDate()
  }
  if (months < 0) {
    years -= 1
    months += 12
  }
  return {
    status: 'born',
    text: `${years}岁${months}个月${days}天`,
  }
}

export function calcAgeText(birthDateStr: string, nowMs: number = Date.now()): string {
  return calcAgeDetail(birthDateStr, nowMs).text
}
