import { lanApiHost } from 'virtual:snow-lan-api-host'

const API_PORT = 8882

function isLoopback(host: string): boolean {
  return host === 'localhost' || host === '127.0.0.1' || host === '::1' || host === '[::1]'
}

function hostnameOf(url: string): string {
  try {
    return new URL(url).hostname
  } catch {
    return ''
  }
}

function resolveApiHost(): string {
  if (typeof window !== 'undefined') {
    const host = window.location.hostname
    // 本机 loopback 打开页面时，必须打本机 API，禁止落到过期局域网 IP（会导致 Failed to fetch）
    if (host && isLoopback(host)) {
      return `http://127.0.0.1:${API_PORT}`
    }
    if (host) {
      const proto = window.location.protocol === 'https:' ? 'https:' : 'http:'
      return `${proto}//${host}:${API_PORT}`
    }
  }
  if (lanApiHost && !isLoopback(hostnameOf(lanApiHost))) {
    return lanApiHost
  }
  const fromEnv = (import.meta.env.VITE_API_HOST as string | undefined)?.replace(/\/$/, '')
  if (fromEnv && !isLoopback(hostnameOf(fromEnv))) {
    return fromEnv
  }
  return `http://127.0.0.1:${API_PORT}`
}

const HOST = resolveApiHost()

export default {
  host: HOST,
  baseURL: HOST,
  kibanaBaseURL: (import.meta.env.VITE_KIBANA_HOST as string | undefined) ?? 'http://localhost:5601',
  chatEndpoint: '/snow/chat',
  defaultChatService: (import.meta.env.VITE_CHAT_SERVICE as string | undefined) ?? 'gemini_service',
  babyCreateEndpoint: '/snow/baby/create',
  babyUpdateEndpoint: '/snow/baby/update',
  babyDeleteEndpoint: '/snow/baby/delete',
  babyListEndpoint: '/snow/baby/list',
  fileUploadEndpoint: '/snow/file/upload',
  seaweedfsUploadEndpoint: '/snow/seaweedfs/upload',
  recordCreateEndpoint: '/snow/record/create',
  recordUpdateEndpoint: '/snow/record/update',
  recordDeleteEndpoint: '/snow/record/delete',
  recordListEndpoint: '/snow/record/list',
  recordDetailEndpoint: '/snow/record/detail',
  recordMapPointsEndpoint: '/snow/record/map_points',
  recordReverseGeocodeEndpoint: '/snow/record/reverse_geocode',
  accountRegisterEndpoint: '/snow/account/register',
  accountLoginEndpoint: '/snow/account/login',
  accountLogoutEndpoint: '/snow/account/logout',
  accountMeEndpoint: '/snow/account/me',
  journalCreateEndpoint: '/snow/journal/create',
  familyInviteEndpoint: '/snow/family/invite',
  familyJoinEndpoint: '/snow/family/join',
  familyMembersEndpoint: '/snow/family/members',
  familyUpdateEndpoint: '/snow/family/update_member',
  milestoneListEndpoint: '/snow/milestone/list',
  milestoneMarkEndpoint: '/snow/milestone/mark',
  growthAddEndpoint: '/snow/growth/add',
  growthCurveEndpoint: '/snow/growth/curve',
  giftCountdownEndpoint: '/snow/gift/countdown',
  giftCountdownNoteEndpoint: '/snow/gift/countdown/note',
  giftCareAddEndpoint: '/snow/gift/care/add',
  giftCareListEndpoint: '/snow/gift/care/list',
  giftCareReportEndpoint: '/snow/gift/care/report',
  giftCapsuleSaveEndpoint: '/snow/gift/capsule/save',
  giftCapsuleListEndpoint: '/snow/gift/capsule/list',
  giftCapsuleEditEndpoint: '/snow/gift/capsule/edit',
  giftAlbumEndpoint: '/snow/gift/album',
  giftCommentEndpoint: '/snow/gift/comment',
  giftCommentDeleteEndpoint: '/snow/gift/comment/delete',
  giftCommentListEndpoint: '/snow/gift/comment/list',
  giftLikeEndpoint: '/snow/gift/like',
  giftPrintEndpoint: '/snow/gift/printbook',
  backupExportEndpoint: '/snow/backup/export',
  backupStatusEndpoint: '/snow/backup/status',
  backupDownloadEndpoint: '/snow/backup/download',
  backupImportEndpoint: '/snow/backup/import',
  weeklyEndpoint: '/snow/weekly',
  weeklyGenerateEndpoint: '/snow/weekly/generate',
  weeklySaveEndpoint: '/snow/weekly/save',
  treeListEndpoint: '/snow/family/tree',
  physicalListEndpoint: '/snow/physical/list',
  physicalAddEndpoint: '/snow/physical/add',
  productListEndpoint: '/snow/product/list',
  productCreateEndpoint: '/snow/product/create',
  productUpdateEndpoint: '/snow/product/update',
  productDeleteEndpoint: '/snow/product/delete',
  productPaywallEndpoint: '/snow/product/paywall',
  paywallListEndpoint: '/snow/paywall/list',
  payProvidersEndpoint: '/snow/pay/providers',
  payCheckoutEndpoint: '/snow/pay/checkout',
  payConfirmMockEndpoint: '/snow/pay/confirm_mock',
  payOrderEndpoint: '/snow/pay/order',
  stripeCallbackListEndpoint: '/snow/stripe/callback/list',
  novelListEndpoint: '/snow/novel/list',
  novelCreateEndpoint: '/snow/novel/create',
  novelDetailEndpoint: '/snow/novel/detail',
  novelSaveEndpoint: '/snow/novel/save',
  novelDeleteEndpoint: '/snow/novel/delete',
  novelEnsureDemoEndpoint: '/snow/novel/ensure_demo',
  novelPlayStateEndpoint: '/snow/novel/playstate',
  deliveryListEndpoint: '/snow/delivery/list',
  deliveryDetailEndpoint: '/snow/delivery/detail',
  deliveryStatsEndpoint: '/snow/delivery/projects/stats',
  deliveryGateRunEndpoint: '/snow/delivery/gate/run',
  skillListEndpoint: '/snow/skill/list',
  skillDetailEndpoint: '/snow/skill/detail',
  skillCreateEndpoint: '/snow/skill/create',
  skillDeleteEndpoint: '/snow/skill/delete',
  skillValidateEndpoint: '/snow/skill/validate',
  skillApplyHintEndpoint: '/snow/skill/apply_hint',
  skillEvalEndpoint: '/snow/skill/eval',
  skillEvalSaveEndpoint: '/snow/skill/eval/save',
  skillEvalSeedEndpoint: '/snow/skill/eval/seed',
  codeLayerScanEndpoint: '/snow/code_layer/scan',
  formulaListEndpoint: '/snow/formula/list',
  formulaDetailEndpoint: '/snow/formula/detail',
  formulaCreateEndpoint: '/snow/formula/create',
  formulaUpdateEndpoint: '/snow/formula/update',
  formulaDeleteEndpoint: '/snow/formula/delete',
  formulaPreviewEndpoint: '/snow/formula/preview',
  dramaProjectListEndpoint: '/snow/drama/project/list',
  dramaProjectCreateEndpoint: '/snow/drama/project/create',
  dramaProjectDetailEndpoint: '/snow/drama/project/detail',
  dramaProjectAdvanceEndpoint: '/snow/drama/project/advance',
  dramaQueuePauseEndpoint: '/snow/drama/project/queue/pause',
  dramaQueueResumeEndpoint: '/snow/drama/project/queue/resume',
  dramaScriptGenerateEndpoint: '/snow/drama/script/generate',
  dramaScriptSaveEndpoint: '/snow/drama/script/save',
  dramaAssetUpsertEndpoint: '/snow/drama/asset/upsert',
  dramaStoryboardEndpoint: '/snow/drama/episode/storyboard',
  dramaShotActionEndpoint: '/snow/drama/shot/action',
  dramaComposeEndpoint: '/snow/drama/compose/run',
  dramaQASubmitEndpoint: '/snow/drama/qa/submit',
  dramaProviderConfigEndpoint: '/snow/drama/provider/config',
  dataCollectRecordsEndpoint: '/snow/data_collect/records',
  dataCollectRecordEndpoint: '/snow/data_collect/record',
  dataCollectRunEndpoint: '/snow/data_collect/run',
  dataCollectScheduleEndpoint: '/snow/data_collect/schedule',
  techInfoListEndpoint: '/snow/tech_info/list',
  techInfoRunEndpoint: '/snow/tech_info/run',
  techInfoScheduleEndpoint: '/snow/tech_info/schedule',
  techInfoPendingEndpoint: '/snow/tech_info/pending_summary',
  techInfoSummaryEndpoint: '/snow/tech_info/item',
  storyJokesListEndpoint: '/snow/story_jokes/list',
  storyJokesRunEndpoint: '/snow/story_jokes/run',
  storyJokesScheduleEndpoint: '/snow/story_jokes/schedule',
  contractWorkspaceEndpoint: '/snow/contract/workspace',
  contractListEndpoint: '/snow/contract/list',
  contractCreateEndpoint: '/snow/contract/create',
  contractItemEndpoint: '/snow/contract',
  contractExportEndpoint: '/snow/contract/export',
  contractImportEndpoint: '/snow/contract/import',
  contractSetProEndpoint: '/snow/contract/set_pro',
  clipperListEndpoint: '/snow/clipper/list',
  clipperCreateEndpoint: '/snow/clipper/create',
  clipperItemEndpoint: '/snow/clipper',
  clipperSetProEndpoint: '/snow/clipper/set_pro',
  devtoolConvertEndpoint: '/snow/devtool/convert',
  devtoolUsageEndpoint: '/snow/devtool/usage',
  devtoolKeyEndpoint: '/snow/devtool/key',
  templatesListEndpoint: '/snow/templates/list',
  templatesDetailEndpoint: '/snow/templates/detail',
  templatesUnlockEndpoint: '/snow/templates/unlock',
  templatesDownloadEndpoint: '/snow/templates/download',
  secondBrainListEndpoint: '/snow/secondbrain/list',
  secondBrainCreateEndpoint: '/snow/secondbrain/create',
  secondBrainItemEndpoint: '/snow/secondbrain',
  secondBrainShareEndpoint: '/snow/secondbrain/share',
  newsletterListEndpoint: '/snow/newsletter/list',
  newsletterDetailEndpoint: '/snow/newsletter/detail',
  newsletterSaveEndpoint: '/snow/newsletter/save',
  newsletterPublishEndpoint: '/snow/newsletter/publish',
  newsletterSubscribeEndpoint: '/snow/newsletter/subscribe',
  newsletterRssEndpoint: '/snow/newsletter/rss.xml',
  aiResumeWorkspaceEndpoint: '/snow/ai_resume/workspace',
  aiResumeRewriteEndpoint: '/snow/ai_resume/rewrite',
  aiResumeSetProEndpoint: '/snow/ai_resume/set_pro',
  aiResumeBuyCreditsEndpoint: '/snow/ai_resume/buy_credits',
  coursesListEndpoint: '/snow/courses/list',
  coursesDetailEndpoint: '/snow/courses/detail',
  coursesMarkLessonEndpoint: '/snow/courses/mark_lesson',
  coursesSetProEndpoint: '/snow/courses/set_pro',
  intelListEndpoint: '/snow/intel/list',
  intelRulesEndpoint: '/snow/intel/rules',
  intelRunEndpoint: '/snow/intel/run',
  intelSetProEndpoint: '/snow/intel/set_pro',
  blogListEndpoint: '/snow/blog/list',
  blogDetailEndpoint: '/snow/blog/detail',
  blogSaveEndpoint: '/snow/blog/save',
  blogPublishEndpoint: '/snow/blog/publish',
  blogUnpublishEndpoint: '/snow/blog/unpublish',
  blogDeleteEndpoint: '/snow/blog/delete',
  blogRevisionsEndpoint: '/snow/blog/revisions',
  blogRestoreEndpoint: '/snow/blog/restore',
  blogViewEndpoint: '/snow/blog/view',
  blogReadingHistoryEndpoint: '/snow/blog/reading_history',
  blogStatsEndpoint: '/snow/blog/stats',
  imapRoomCreateEndpoint: '/snow/imap/room/create',
  imapRoomJoinEndpoint: '/snow/imap/room/join',
  imapRoomStateEndpoint: '/snow/imap/room/state',
  imapRoomLeaveEndpoint: '/snow/imap/room/leave',
  imapRoomSyncEndpoint: '/snow/imap/room/sync',
  imapRouteEndpoint: '/snow/imap/route',
  getChatURL(): string {
    return `${this.baseURL}${this.chatEndpoint}`
  },
}
