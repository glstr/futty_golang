declare global {
  interface BabyProfile {
    id: number
    ownerUserId: number
    name: string
    nickname?: string
    gender: 1 | 2 | 3
    birthDate: string
    birthTime?: string
    avatarMediaId?: number
    zodiacSign?: string
    constellation?: string
    birthWeightG?: number
    birthHeightCm?: number
    birthPlace?: string
    ageDays?: number
    status?: number
    createdAt?: number
    updatedAt?: number
    deletedAt?: number
  }

  interface BabyCreateReq {
    ownerUserId: number
    name: string
    nickname?: string
    gender?: 1 | 2 | 3
    birthDate: string
    birthTime?: string
    avatarMediaId?: number
    birthWeightG?: number
    birthHeightCm?: number
    birthPlace?: string
  }

  interface BabyUpdateReq {
    id: number
    ownerUserId: number
    name?: string
    nickname?: string
    gender?: 1 | 2 | 3
    birthDate?: string
    birthTime?: string
    avatarMediaId?: number
    birthWeightG?: number
    birthHeightCm?: number
    birthPlace?: string
  }

  interface BabyListReq {
    ownerUserId: number
  }

  interface BabyCreateResp {
    babyId: number
  }

  interface BabyUpdateResp {
    success: boolean
  }

  interface BabyListResp {
    list: BabyProfile[]
  }

  interface CommonResponse<T> {
    errorCode: number
    errorMsg: string
    requestId: number
    data?: T
  }
}

export {}
