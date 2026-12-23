<template>
  <div class="payment-transfer">
    <h2>{{ title }}</h2>
    <p v-if="!ready" class="muted">Реквизиты счёта для этого лота ещё не указаны организатором.</p>
    <template v-else>
      <p class="muted">Перевод по реквизитам ГОСТ Р 56042 (ST00012). Отсканируйте QR в приложении банка или скопируйте данные.</p>
      <div class="payment-transfer__grid">
        <div>
          <p class="meta"><strong>Получатель:</strong> {{ lot.payee_name }}</p>
          <p class="meta"><strong>ИНН:</strong> {{ lot.payee_inn }}</p>
          <p class="meta" v-if="lot.payee_kpp"><strong>КПП:</strong> {{ lot.payee_kpp }}</p>
          <p class="meta"><strong>Банк:</strong> {{ lot.bank_name }}</p>
          <p class="meta"><strong>БИК:</strong> {{ lot.bank_bic }}</p>
          <p class="meta"><strong>Р/с:</strong> {{ lot.bank_account }}</p>
          <p class="meta"><strong>К/с:</strong> {{ lot.bank_corr_account }}</p>
          <p class="meta" v-if="amountRub > 0"><strong>Сумма:</strong> {{ formatMoney(amountRub) }}</p>
          <p class="meta"><strong>Назначение:</strong> {{ PAYMENT_PURPOSE }}</p>
        </div>
        <div class="payment-transfer__qr" v-if="qrDataUrl">
          <img :src="qrDataUrl" alt="QR для перевода по стандарту ЦБ РФ" width="220" height="220" />
          <p class="meta" style="text-align:center;margin-top:0.5rem">QR для банковского приложения</p>
        </div>
      </div>
      <p v-if="qrError" class="error">{{ qrError }}</p>
    </template>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import QRCode from 'qrcode'
import { formatMoney } from '../api'
import { buildPaymentQRPayload, hasPaymentDetails, PAYMENT_PURPOSE } from '../paymentQr'

const props = defineProps({
  lot: { type: Object, required: true },
  amountRub: { type: Number, default: 0 },
  title: { type: String, default: 'Реквизиты для перевода' },
})

const qrDataUrl = ref('')
const qrError = ref('')

const ready = computed(() => hasPaymentDetails(props.lot))

async function refreshQr() {
  qrDataUrl.value = ''
  qrError.value = ''
  if (!ready.value || !(Number(props.amountRub) > 0)) return
  try {
    const payload = buildPaymentQRPayload(props.lot, props.amountRub)
    qrDataUrl.value = await QRCode.toDataURL(payload, {
      errorCorrectionLevel: 'M',
      margin: 2,
      width: 220,
      color: { dark: '#111111', light: '#ffffff' },
    })
  } catch (e) {
    qrError.value = e.message || 'Не удалось построить QR'
  }
}

watch(() => [props.lot, props.amountRub], refreshQr, { immediate: true, deep: true })
</script>

<style scoped>
.payment-transfer__grid {
  display: grid;
  gap: 1.25rem;
  grid-template-columns: 1fr;
  margin-top: 0.75rem;
}
@media (min-width: 720px) {
  .payment-transfer__grid {
    grid-template-columns: 1fr auto;
    align-items: start;
  }
}
.payment-transfer__qr {
  justify-self: start;
}
.payment-transfer__qr img {
  display: block;
  border: 1px solid var(--line);
  background: #fff;
}
</style>
