<script setup>
// Kamera, ktorá hľadá QR kód zamestnanca. Snímky sa spracujú v tablete,
// nikam sa neposielajú; von ide iba prečítaný kód (udalosť code).
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { cameraErrorText, scanFrame } from '../lib/qrcam.js'

const props = defineProps({ timeout: { type: Number, default: 30000 } })
const emit = defineEmits(['code', 'close'])
const video = ref(null)
const error = ref('')
const facing = ref('user') // tablet na stene má kameru spredu
let stream = null
let timer = null
let stopAt = 0
const canvas = document.createElement('canvas')

function stop() {
  clearInterval(timer)
  timer = null
  stream?.getTracks().forEach((t) => t.stop())
  stream = null
}

function tick() {
  const v = video.value
  if (!v || v.readyState < 2 || !v.videoWidth) return
  if (Date.now() > stopAt) {
    emit('close')
    return
  }
  // stačí malá snímka — QR kód drží zamestnanec blízko kamery
  const scale = Math.min(1, 640 / Math.max(v.videoWidth, v.videoHeight))
  canvas.width = Math.round(v.videoWidth * scale)
  canvas.height = Math.round(v.videoHeight * scale)
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  ctx.drawImage(v, 0, 0, canvas.width, canvas.height)
  const code = scanFrame(ctx.getImageData(0, 0, canvas.width, canvas.height))
  if (code) {
    stop()
    emit('code', code)
  }
}

async function start() {
  stop()
  error.value = ''
  try {
    stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: facing.value, width: { ideal: 1280 } }, audio: false })
    video.value.srcObject = stream
    await video.value.play()
    stopAt = Date.now() + props.timeout
    timer = setInterval(tick, 200)
  } catch (e) {
    error.value = cameraErrorText(e)
  }
}

function flip() {
  facing.value = facing.value === 'user' ? 'environment' : 'user'
  start()
}

onMounted(start)
onBeforeUnmount(stop)
</script>

<template>
  <section class="qrcam" aria-label="Čítanie QR kódu kamerou">
    <p v-if="error" class="cam-error" role="alert">{{ error }}</p>
    <template v-else>
      <div class="frame">
        <video ref="video" playsinline muted :class="{ mirror: facing === 'user' }" />
        <div class="target" aria-hidden="true" />
      </div>
      <p class="cam-hint">Ukážte svoj QR kód kamere.</p>
    </template>
    <div class="cam-actions">
      <button v-if="!error" type="button" class="cam-btn" @click="flip"><i class="pi pi-sync" /> Druhá kamera</button>
      <button type="button" class="cam-btn" @click="emit('close')"><i class="pi pi-times" /> Zavrieť</button>
    </div>
  </section>
</template>

<style scoped>
.qrcam {
  grid-column: 1 / -1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}
.frame {
  position: relative;
  width: min(100%, 420px);
  aspect-ratio: 1;
  background: #10202f;
  border-radius: 6px;
  overflow: hidden;
}
video {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
video.mirror {
  transform: scaleX(-1);
}
.target {
  position: absolute;
  inset: 14%;
  border: 3px solid rgba(255, 255, 255, 0.85);
  border-radius: 6px;
}
.cam-hint,
.cam-error {
  margin: 0;
  font-size: var(--fs-lg, 1.15rem);
  text-align: center;
}
.cam-error {
  color: var(--tone-overdue);
}
.cam-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: center;
}
.cam-btn {
  min-height: 48px;
  padding: 0 18px;
  font: inherit;
  font-size: var(--fs-md);
  border: 1px solid var(--line, #c9d2dc);
  border-radius: 4px;
  background: #fff;
  color: var(--ink, #1f3a5c);
  cursor: pointer;
}
.cam-btn .pi {
  margin-right: 6px;
}
@media (prefers-reduced-motion: no-preference) {
  .target {
    animation: none;
  }
}
</style>
