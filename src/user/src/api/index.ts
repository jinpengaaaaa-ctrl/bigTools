// Re-export client instances and ApiResponse
export { api, userApi } from './client'
export type { ApiResponse } from './client'

// Re-export all types
export type {
    UserProfileData,
    PublicMemberLevel,
    UpdateUserProfilePayload,
    UserLoginLogItem,
    SendChangeEmailCodePayload,
    ChangeEmailPayload,
    ChangeUserPasswordPayload,
    TelegramAuthPayload,
    TelegramMiniAppAuthPayload,
    TelegramBindingData,
    WalletAccountData,
    WalletTransactionData,
    WalletRechargePayload,
    WalletRechargeOrderData,
    WalletRechargeResult,
    GiftCardRedeemResult,
    AffiliateDashboardData,
    AffiliateCommissionData,
    AffiliateWithdrawData,
    AffiliateWithdrawApplyPayload,
    CreatePaymentPayload,
    PaymentCreateResult,
    CaptchaPayload,
} from './types'
export type {
    AfterSaleDetail,
    AfterSaleMessage,
    AfterSaleStatusHistory,
    AfterSaleTicket,
    CreateAfterSalePayload,
    GuestAfterSaleCredentials,
    GuestCreateAfterSalePayload,
} from './afterSale'

// Re-export domain APIs
export { productAPI, postAPI, bannerAPI, categoryAPI, memberLevelAPI } from './product'
export { userAuthAPI, captchaAPI, configAPI } from './auth'
export { userProfileAPI } from './user'
export { userOrderAPI, guestOrderAPI, paymentAPI } from './order'
export { userAfterSaleAPI, guestAfterSaleAPI } from './afterSale'
export { walletAPI, giftCardAPI } from './wallet'
export { affiliateAPI } from './affiliate'
export { apiCredentialAPI } from './credential'

// Default export for backward compatibility
export { default } from './client'
