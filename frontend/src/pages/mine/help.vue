<script setup lang="ts">
function goBack() {
  uni.navigateBack()
}

const faqs = [
  {
    q: '锦囊是什么？',
    a: '锦囊是基于日历节点和您设置的联系人信息，为您生成的个性化建议。包含日常锦囊、节点锦囊和专项锦囊三种类型。'
  },
  {
    q: '如何获得更多专项锦囊配额？',
    a: '新用户默认有3次免费配额。您可以通过邀请好友、每日签到、分享锦囊等方式获得更多配额。'
  },
  {
    q: '账号注销后会怎样？',
    a: '提交注销申请后，账号将在7天后永久删除。期间您可以撤销注销。注销后所有个人数据将被删除，无法恢复。'
  },
  {
    q: '如何导出我的数据？',
  a: '在"我的-隐私管理"中可以申请数据导出。系统会生成包含您的联系人、节点、锦囊等数据的JSON或CSV文件。'
  }
]
</script>

<template>
  <view class="page">
    <view class="header">
      <text class="back" @tap="goBack">‹</text>
      <text class="title">帮助与反馈</text>
      <view class="placeholder"></view>
    </view>

    <view class="section">
      <text class="section-title">常见问题</text>
      <view class="faq-list">
        <view v-for="(item, i) in faqs" :key="i" class="faq-item">
          <text class="faq-q">Q: {{ item.q }}</text>
          <text class="faq-a">A: {{ item.a }}</text>
        </view>
      </view>
    </view>

    <view class="section">
      <text class="section-title">联系我们</text>
      <view class="contact-card">
        <text class="contact-item">邮箱: support@jinang.example.com</text>
        <text class="contact-item">工作时间: 周一至周五 9:00-18:00</text>
      </view>
    </view>

    <view class="version">锦囊 MVP v1.0</view>
  </view>
</template>

<style lang="scss" scoped>
.page { min-height: 100vh; background: #f8f9fa; padding-bottom: 48rpx; }
.header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 48rpx 32rpx 24rpx; background: #fff;
}
.back { font-size: 48rpx; color: #333; }
.title { font-size: 36rpx; font-weight: 600; }
.placeholder { width: 48rpx; }
.section { padding: 48rpx 32rpx; }
.section-title { display: block; font-size: 32rpx; font-weight: 600; margin-bottom: 24rpx; }
.faq-list { display: flex; flex-direction: column; gap: 24rpx; }
.faq-item {
  background: #fff; padding: 32rpx; border-radius: 16rpx;
}
.faq-q { display: block; font-size: 30rpx; color: #333; font-weight: 600; margin-bottom: 16rpx; }
.faq-a { display: block; font-size: 28rpx; color: #666; line-height: 1.6; }
.contact-card {
  background: #fff; padding: 32rpx; border-radius: 16rpx;
}
.contact-item { display: block; font-size: 30rpx; color: #666; margin-bottom: 16rpx; }
.contact-item:last-child { margin-bottom: 0; }
.version { text-align: center; font-size: 24rpx; color: #bbb; margin-top: 48rpx; }
</style>
