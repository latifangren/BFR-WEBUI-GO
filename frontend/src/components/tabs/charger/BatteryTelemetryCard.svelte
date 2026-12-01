<script lang="ts">
  import {
    Activity,
    Battery,
    BatteryCharging,
    BatteryWarning,
    Cpu,
    Flame,
    Layers,
    Thermometer,
    Zap,
  } from '@lucide/svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { ChargerStatusResponse } from '../../../types/network'
  import { fireSakugaFx } from '../../../lib/sakuga-fx'
  import Badge from '../../ui/Badge.svelte'
  import Button from '../../ui/Button.svelte'
  import Card from '../../ui/Card.svelte'
  import { formatCurrent } from './format'

  interface Props {
    status: ChargerStatusResponse
    startPercent: number
    stopPercent: number
    isToggling: boolean
    activeProfileName?: string
    activeProfileIsBypass: boolean
    onToggleManualCut: () => void
  }

  let {
    status,
    startPercent,
    stopPercent,
    isToggling,
    activeProfileName,
    activeProfileIsBypass,
    onToggleManualCut,
  }: Props = $props()

  let isIdleBypass = $derived(
    status.battery.is_idle ||
      (status.battery.is_online &&
        status.charging_disabled &&
        Math.abs(status.battery.current_now) <= 30)
  )
  let isCharging = $derived(
    !status.charging_disabled &&
      (status.battery.status?.toLowerCase().includes('charge') ||
        (status.battery.is_online && status.battery.current_now > 15))
  )
  let isDischarging = $derived(
    status.battery.status?.toLowerCase().includes('discharg') ||
      (!status.battery.is_online && status.battery.current_now < -15)
  )
  let isOverheating = $derived(status.battery.temperature > 42)

  let batteryCardEl: HTMLDivElement | null = $state(null)
  let prevCharging: boolean | null = $state(null)
  $effect(() => {
    const now = isCharging
    if (prevCharging === false && now && batteryCardEl) {
      fireSakugaFx(batteryCardEl, 'charge')
    }
    prevCharging = now
  })

  let currentRateColor = $derived(
    isIdleBypass
      ? 'text-emerald-400'
      : isCharging
        ? 'text-amber-400'
        : status.battery.current_now < -800
          ? 'text-red-400'
          : 'text-zinc-200'
  )
  let currentRateLabel = $derived(
    isIdleBypass
      ? $LL.charger.rate.idleBypass()
      : isCharging
        ? $LL.charger.rate.charging()
        : isDischarging
          ? $LL.charger.rate.discharging()
          : $LL.charger.rate.standby()
  )
</script>

  <!-- CARD 1: Live Battery & Hardware Telemetry -->
  <Card
    title={$LL.charger.telemetry.title()}
    subtitle={$LL.charger.telemetry.subtitle()}
    tone="ice"
  >
    {#snippet action()}
      <div class="flex items-center gap-1.5">
        {#if isIdleBypass}
          <Badge variant="success" class="flex items-center gap-1">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
            {$LL.charger.telemetry.idleBypassBadge()}
          </Badge>
        {:else if isCharging}
          <Badge variant="warning" class="flex items-center gap-1">
            <Zap class="w-3 h-3 text-amber-400" />
            {$LL.charger.telemetry.charging()}
          </Badge>
        {:else if isDischarging}
          <Badge variant="info">{$LL.charger.telemetry.discharging()}</Badge>
        {:else}
          <Badge variant="default">{status.battery.status || $LL.charger.telemetry.standby()}</Badge>
        {/if}

        {#if status.charging_disabled}
          <Badge variant="danger">{$LL.charger.telemetry.cutoffActive()}</Badge>
        {/if}
      </div>
    {/snippet}

    <div class="space-y-5">
      <!-- Battery Meter Graphic & Percentage -->
      <div
        bind:this={batteryCardEl}
        class="p-4 bg-card-sub border-2 border-border rounded-lg shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)] space-y-3"
      >
        <div class="flex items-end justify-between">
          <div class="flex items-center gap-3">
            <div class="relative">
              {#if isCharging}
                <BatteryCharging class="w-10 h-10 text-amber-400 animate-pulse" />
              {:else if status.battery.capacity <= 20}
                <BatteryWarning class="w-10 h-10 text-red-500" />
              {:else}
                <Battery class="w-10 h-10 text-foreground" />
              {/if}
            </div>
            <div>
              <div class="flex items-baseline gap-2">
                <span class="text-4xl sm:text-5xl font-mono font-black text-foreground tracking-tight">
                  {status.battery.capacity >= 0 ? status.battery.capacity : '--'}
                </span>
                <span class="text-xl font-mono font-bold text-muted">%</span>
              </div>
              <span class="text-[11px] font-mono text-muted uppercase font-bold tracking-wider">
                {$LL.charger.telemetry.batteryLevel()}
              </span>
            </div>
          </div>

          <!-- Quick status indicators -->
          <div class="text-right space-y-1">
            <div class="text-xs font-mono font-bold text-foreground">
              {status.battery.is_online ? $LL.charger.telemetry.acPlugged() : $LL.charger.telemetry.batteryOnly()}
            </div>
            <div class="text-[10px] font-mono text-muted uppercase">
              {$LL.charger.telemetry.gateLabel()} {status.charging_disabled ? $LL.charger.telemetry.gateForcedOff() : $LL.charger.telemetry.gateNormal()}
            </div>
          </div>
        </div>

        <!-- Visual Progress Bar with Threshold Markers -->
        <div class="space-y-1 pt-1">
          <div
            class="h-8 w-full bg-black/50 border-2 border-border rounded overflow-hidden relative shadow-[inset_0_2px_4px_rgba(0,0,0,0.5)] flex items-center"
          >
            <!-- Start Limit Indicator Line -->
            {#if startPercent > 0 && startPercent < 100}
              <div
                class="absolute top-0 bottom-0 w-0.5 bg-emerald-400 z-20 pointer-events-none"
                style="left: {startPercent}%;"
                title={$LL.charger.telemetry.resumeTitle({ value: startPercent })}
              >
                <div class="w-2 h-2 -ml-0.75 -mt-0.5 bg-emerald-400 rotate-45"></div>
              </div>
            {/if}

            <!-- Stop Limit Indicator Line -->
            {#if stopPercent > 0 && stopPercent <= 100}
              <div
                class="absolute top-0 bottom-0 w-0.5 bg-amber-400 z-20 pointer-events-none"
                style="left: {stopPercent}%;"
                title={$LL.charger.telemetry.stopTitle({ value: stopPercent })}
              >
                <div class="w-2 h-2 -ml-0.75 -mt-0.5 bg-amber-400 rotate-45"></div>
              </div>
            {/if}

            <!-- Inner Fill Bar -->
            <div
              class="h-full transition-all duration-500 ease-out {isIdleBypass
                ? 'bg-emerald-500'
                : isCharging
                  ? 'bg-gradient-to-r from-amber-500 via-yellow-400 to-amber-300'
                  : status.battery.capacity <= 20
                    ? 'bg-red-500'
                    : 'bg-accent'}"
              style="width: {Math.max(0, Math.min(100, status.battery.capacity))}%;"
            ></div>

            <!-- Overlay Text on Bar -->
            <div
              class="absolute inset-0 flex items-center justify-between px-3 text-[10px] font-mono font-bold text-white drop-shadow pointer-events-none"
            >
              <span>0%</span>
              <span class="text-zinc-300 font-normal">
                {$LL.charger.telemetry.overlay({ start: startPercent, stop: stopPercent })}
              </span>
              <span>100%</span>
            </div>
          </div>

          <div class="flex justify-between text-[10px] font-mono text-muted px-1">
            <span class="flex items-center gap-1 text-emerald-400">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
              {$LL.charger.telemetry.startThreshold({ value: startPercent })}
            </span>
            <span class="flex items-center gap-1 text-amber-400">
              <span class="w-1.5 h-1.5 rounded-full bg-amber-400"></span>
              {$LL.charger.telemetry.stopThreshold({ value: stopPercent })}
            </span>
          </div>
        </div>
      </div>

      <!-- Overheating Alert Banner (if > 42°C) -->
      {#if isOverheating}
        <div
          class="p-3 bg-red-950/50 border-2 border-red-500 rounded-lg text-red-200 font-mono text-xs flex items-center justify-between animate-pulse shadow-[2px_2px_0px_#000]"
        >
          <div class="flex items-center gap-2.5">
            <Flame class="w-5 h-5 text-red-500 shrink-0" />
            <div>
              <span class="font-bold text-red-400 uppercase tracking-wider block">
                {$LL.charger.telemetry.thermalTitle({ temp: status.battery.temperature.toFixed(1) })}
              </span>
              <span class="text-[11px] text-red-300">
                {$LL.charger.telemetry.thermalBody()}
              </span>
            </div>
          </div>
          {#if !status.charging_disabled}
            <Button
              variant="danger"
              size="sm"
              onclick={onToggleManualCut}
              disabled={isToggling}
            >
              {$LL.charger.telemetry.cutPowerNow()}
            </Button>
          {/if}
        </div>
      {/if}

      <!-- 4 Metrik Grid -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <!-- Metric 1: Current Now -->
        <div
          class="p-3 bg-card-sub border-2 border-border rounded-lg shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)]"
        >
          <div
            class="flex items-center justify-between text-[10px] font-mono text-muted uppercase font-bold"
          >
            <span>{$LL.charger.telemetry.currentFlow()}</span>
            <Activity class="w-3.5 h-3.5 text-accent" />
          </div>
          <div class="text-xl sm:text-2xl font-mono font-black mt-1 {currentRateColor}">
            {formatCurrent(status.battery.current_now)}
          </div>
          <div class="text-[10px] font-mono text-muted mt-0.5 truncate">
            {currentRateLabel}
          </div>
        </div>

        <!-- Metric 2: Voltage Now -->
        <div
          class="p-3 bg-card-sub border-2 border-border rounded-lg shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)]"
        >
          <div
            class="flex items-center justify-between text-[10px] font-mono text-muted uppercase font-bold"
          >
            <span>{$LL.charger.telemetry.voltage()}</span>
            <Zap class="w-3.5 h-3.5 text-cyan-400" />
          </div>
          <div class="text-xl sm:text-2xl font-mono font-black text-cyan-400 mt-1">
            {status.battery.voltage_now > 0
              ? status.battery.voltage_now.toFixed(2)
              : '--'} V
          </div>
          <div class="text-[10px] font-mono text-muted mt-0.5 truncate">
            {$LL.charger.telemetry.busPotential()}
          </div>
        </div>

        <!-- Metric 3: Temperature -->
        <div
          class="p-3 bg-card-sub border-2 border-border rounded-lg shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)] {isOverheating
            ? 'border-red-500 bg-red-950/20'
            : ''}"
        >
          <div
            class="flex items-center justify-between text-[10px] font-mono text-muted uppercase font-bold"
          >
            <span>{$LL.charger.telemetry.temperature()}</span>
            <Thermometer
              class="w-3.5 h-3.5 {isOverheating
                ? 'text-red-500 animate-bounce'
                : 'text-amber-400'}"
            />
          </div>
          <div
            class="text-xl sm:text-2xl font-mono font-black mt-1 {isOverheating
              ? 'text-red-500'
              : 'text-amber-400'}"
          >
            {status.battery.temperature > 0
              ? status.battery.temperature.toFixed(1)
              : '--'} °C
          </div>
          <div class="text-[10px] font-mono text-muted mt-0.5 truncate">
            {isOverheating ? $LL.charger.telemetry.criticalHigh() : $LL.charger.telemetry.normalOperating()}
          </div>
        </div>

        <!-- Metric 4: Power Supply -->
        <div
          class="p-3 bg-card-sub border-2 border-border rounded-lg shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)]"
        >
          <div
            class="flex items-center justify-between text-[10px] font-mono text-muted uppercase font-bold"
          >
            <span>{$LL.charger.telemetry.powerSource()}</span>
            <Cpu class="w-3.5 h-3.5 text-accent" />
          </div>
          <div class="text-base sm:text-lg font-mono font-black text-foreground mt-1 truncate">
            {status.battery.power_supply ? status.battery.power_supply.toUpperCase() : 'BATTERY'}
          </div>
          <div class="text-[10px] font-mono text-muted mt-0.5 truncate">
            {status.battery.is_online ? $LL.charger.telemetry.externalPowered() : $LL.charger.telemetry.unplugged()}
          </div>
        </div>
      </div>

      <!-- Active Switch Detection Strip -->
      <div
        class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-2 p-2.5 bg-black/30 border border-border rounded font-mono text-xs"
      >
        <div class="flex items-center gap-2 overflow-hidden">
          <Layers class="w-4 h-4 text-accent shrink-0" />
          <span class="text-muted">{$LL.charger.telemetry.activeSwitch()}</span>
          <span class="font-bold text-foreground truncate">
            {activeProfileName || status.detected_type || $LL.charger.telemetry.autoDetection()}
          </span>
          {#if activeProfileIsBypass}
            <Badge variant="success" class="text-[9px]">{$LL.charger.telemetry.bypass()}</Badge>
          {/if}
        </div>
        {#if status.detected_path}
          <span class="text-[10px] text-muted truncate max-w-xs font-mono">
            {status.detected_path}
          </span>
        {/if}
      </div>
    </div>
  </Card>
