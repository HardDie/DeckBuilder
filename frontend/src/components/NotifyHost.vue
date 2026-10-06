<template>
  <span hidden />
</template>

<script setup>
// Gives notify.js naive-ui's message API. It must sit inside n-message-provider.
import { useMessage } from 'naive-ui'
import { setMessageApi } from '@/notify'

setMessageApi(useMessage())
</script>
