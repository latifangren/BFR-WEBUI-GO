<script lang="ts">
  import { Copy, Folder, Laptop, Monitor, Play, Smartphone, Terminal } from '@lucide/svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import Badge from '../../ui/Badge.svelte'
  import Card from '../../ui/Card.svelte'

  interface Props {
    targetIp: string
    targetPort: number
    authRequired: boolean
    username: string
    onCopy: (value: string) => void
  }

  let { targetIp, targetPort, authRequired, username, onCopy }: Props = $props()
  let activeOsTab = $state<'windows' | 'android' | 'macos' | 'linux'>('windows')
</script>

  <!-- KARTU 3: OS Mount & Connection Guide (Interactive Tabs) -->
  <Card
    title={$LL.nas.guide.title()}
    subtitle={$LL.nas.guide.subtitle()}
    tone="lavender"
  >
    <div class="space-y-5 font-mono text-xs">
      <!-- OS Selector Tabs -->
      <div
        class="flex items-center gap-2 border-b border-border pb-3 overflow-x-auto select-none"
      >
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg border-2 font-mono font-bold text-xs flex items-center gap-1.5 transition-all cursor-pointer whitespace-nowrap {activeOsTab ===
          'windows'
            ? 'border-accent bg-accent text-accent-text shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)]'
            : 'border-border bg-card-sub text-muted hover:text-foreground'}"
          onclick={() => (activeOsTab = 'windows')}
        >
          <Monitor class="w-3.5 h-3.5" />
          <span>{$LL.nas.guide.windows()}</span>
        </button>

        <button
          type="button"
          class="px-3 py-1.5 rounded-lg border-2 font-mono font-bold text-xs flex items-center gap-1.5 transition-all cursor-pointer whitespace-nowrap {activeOsTab ===
          'android'
            ? 'border-accent bg-accent text-accent-text shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)]'
            : 'border-border bg-card-sub text-muted hover:text-foreground'}"
          onclick={() => (activeOsTab = 'android')}
        >
          <Smartphone class="w-3.5 h-3.5" />
          <span>{$LL.nas.guide.android()}</span>
        </button>

        <button
          type="button"
          class="px-3 py-1.5 rounded-lg border-2 font-mono font-bold text-xs flex items-center gap-1.5 transition-all cursor-pointer whitespace-nowrap {activeOsTab ===
          'macos'
            ? 'border-accent bg-accent text-accent-text shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)]'
            : 'border-border bg-card-sub text-muted hover:text-foreground'}"
          onclick={() => (activeOsTab = 'macos')}
        >
          <Laptop class="w-3.5 h-3.5" />
          <span>{$LL.nas.guide.macos()}</span>
        </button>

        <button
          type="button"
          class="px-3 py-1.5 rounded-lg border-2 font-mono font-bold text-xs flex items-center gap-1.5 transition-all cursor-pointer whitespace-nowrap {activeOsTab ===
          'linux'
            ? 'border-accent bg-accent text-accent-text shadow-[2px_2px_0px_#000] dark:shadow-[2px_2px_0px_rgba(255,255,255,0.05)]'
            : 'border-border bg-card-sub text-muted hover:text-foreground'}"
          onclick={() => (activeOsTab = 'linux')}
        >
          <Terminal class="w-3.5 h-3.5" />
          <span>{$LL.nas.guide.linux()}</span>
        </button>
      </div>

      <!-- Tab Content: Windows -->
      {#if activeOsTab === 'windows'}
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <span class="font-bold text-foreground uppercase tracking-wider">
              {$LL.nas.guide.windowsTitle()}
            </span>
            <Badge variant="info">WebDAV</Badge>
          </div>

          <ol class="space-y-2.5 text-zinc-300">
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">1</span>
              <span>{$LL.nas.guide.winStep1A()}<strong>File Explorer</strong>{$LL.nas.guide.winStep1B()}<strong>This PC</strong>{$LL.nas.guide.winStep1C()}<strong>"Map network drive..."</strong>{$LL.nas.guide.winStep1D()}</span>
            </li>
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">2</span>
              <span>{$LL.nas.guide.winStep2A()}<code>Z:</code>{$LL.nas.guide.winStep2B()}</span>
            </li>
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">3</span>
              <div class="space-y-1 w-full">
                <span>{$LL.nas.guide.winStep3()}</span>
                <div class="flex items-center gap-2 p-2 bg-black/60 border border-border rounded font-mono text-xs">
                  <code class="text-accent font-bold select-all">http://{targetIp}:{targetPort}/</code>
                  <button
                    type="button"
                    class="ml-auto text-muted hover:text-foreground cursor-pointer"
                    onclick={() => onCopy(`http://${targetIp}:${targetPort}/`)}
                  >
                    <Copy class="w-3.5 h-3.5" />
                  </button>
                </div>
                <span class="text-[10px] text-muted block">
                  {$LL.nas.guide.winAltA()}<code>\\{targetIp}@{targetPort}\DavWWWRoot</code>
                </span>
              </div>
            </li>
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">4</span>
              <span>
                {#if authRequired}
                  {$LL.nas.guide.winStep4AuthA()}<strong>"Connect using different credentials"</strong>{$LL.nas.guide.winStep4AuthB()}<code>{username}</code>{$LL.nas.guide.winStep4AuthC()}
                {:else}
                  {$LL.nas.guide.winStep4GuestA()}<strong>Finish</strong>{$LL.nas.guide.winStep4GuestB()}
                {/if}
              </span>
            </li>
          </ol>

          <div class="p-3 bg-card-sub border border-border rounded text-[11px] text-muted space-y-1">
            <span class="font-bold text-amber-400 block">{$LL.nas.guide.winNoticeTitle()}</span>
            <p>
              {$LL.nas.guide.winNoticeA()}<code>BasicAuthLevel = 2</code>{$LL.nas.guide.winNoticeB()}<code>HKLM\SYSTEM\CurrentControlSet\Services\WebClient\Parameters</code>{$LL.nas.guide.winNoticeC()}<strong>RaiDrive</strong>{$LL.nas.guide.winNoticeD()}<strong>Cyberduck</strong>{$LL.nas.guide.winNoticeE()}
            </p>
          </div>
        </div>
      {/if}

      <!-- Tab Content: Android & iOS -->
      {#if activeOsTab === 'android'}
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <span class="font-bold text-foreground uppercase tracking-wider">
              {$LL.nas.guide.androidTitle()}
            </span>
            <Badge variant="success">Solid / MiX / VLC</Badge>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <!-- Solid Explorer / MiXplorer -->
            <div class="p-3 bg-card-sub border-2 border-border rounded-lg space-y-2">
              <span class="font-bold text-foreground text-xs uppercase flex items-center gap-1.5">
                <Folder class="w-3.5 h-3.5 text-accent" />
                Solid Explorer / MiXplorer
              </span>
              <ol class="space-y-1 text-[11px] text-zinc-300">
                <li>1. {$LL.nas.guide.andStep1A()}<strong>+</strong>{$LL.nas.guide.andStep1B()}<strong>Storage Manager</strong>{$LL.nas.guide.andStep1C()}</li>
                <li>2. {$LL.nas.guide.andStep2A()}<strong>WebDAV</strong>{$LL.nas.guide.andStep2B()}</li>
                <li>3. {$LL.nas.guide.andStep3A()}<code>{targetIp}</code>{$LL.nas.guide.andStep3B()}<code>{targetPort}</code>{$LL.nas.guide.andStep3C()}</li>
                <li>4. {$LL.nas.guide.andStep4A()}<code>/</code>{$LL.nas.guide.andStep4B()}</li>
                {#if authRequired}
                  <li>5. {$LL.nas.guide.andStep5A()}<code>{username}</code>{$LL.nas.guide.andStep5B()}</li>
                {/if}
              </ol>
            </div>

            <!-- VLC Media Player -->
            <div class="p-3 bg-card-sub border-2 border-border rounded-lg space-y-2">
              <span class="font-bold text-foreground text-xs uppercase flex items-center gap-1.5">
                <Play class="w-3.5 h-3.5 text-amber-400" />
                {$LL.nas.guide.vlcTitle()}
              </span>
              <ol class="space-y-1 text-[11px] text-zinc-300">
                <li>1. {$LL.nas.guide.vlcStep1()}</li>
                <li>2. {$LL.nas.guide.vlcStep2A()}<strong>Browse</strong>{$LL.nas.guide.vlcStep2B()}<strong>Local Network</strong>{$LL.nas.guide.vlcStep2C()}</li>
                <li>3. {$LL.nas.guide.vlcStep3()}</li>
                <li>4. {$LL.nas.guide.vlcStep4()}</li>
              </ol>
            </div>
          </div>
        </div>
      {/if}

      <!-- Tab Content: macOS -->
      {#if activeOsTab === 'macos'}
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <span class="font-bold text-foreground uppercase tracking-wider">
              {$LL.nas.guide.macosTitle()}
            </span>
            <Badge variant="info">Cmd + K</Badge>
          </div>

          <ol class="space-y-2.5 text-zinc-300">
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">1</span>
              <span>{$LL.nas.guide.macStep1A()}<strong>Finder</strong>{$LL.nas.guide.macStep1B()}</span>
            </li>
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">2</span>
              <span>{$LL.nas.guide.macStep2A()}<kbd class="px-1.5 py-0.5 rounded bg-black/60 border border-border text-foreground font-mono">Cmd + K</kbd>{$LL.nas.guide.macStep2B()}<strong>Go -&gt; Connect to Server...</strong>{$LL.nas.guide.macStep2C()}</span>
            </li>
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">3</span>
              <div class="space-y-1 w-full">
                <span>{$LL.nas.guide.macStep3()}</span>
                <div class="flex items-center gap-2 p-2 bg-black/60 border border-border rounded font-mono text-xs">
                  <code class="text-accent font-bold select-all">http://{targetIp}:{targetPort}/</code>
                  <button
                    type="button"
                    class="ml-auto text-muted hover:text-foreground cursor-pointer"
                    onclick={() => onCopy(`http://${targetIp}:${targetPort}/`)}
                  >
                    <Copy class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </li>
            <li class="flex items-start gap-2">
              <span class="w-5 h-5 rounded bg-accent/20 text-accent font-black flex items-center justify-center shrink-0">4</span>
              <span>
                {$LL.nas.guide.macStep4A()}<strong>Connect</strong>{$LL.nas.guide.macStep4B()}
                {#if authRequired}
                  {$LL.nas.guide.macStep4AuthA()}<strong>Registered User</strong>{$LL.nas.guide.macStep4AuthB()}<code>{username}</code>{$LL.nas.guide.macStep4AuthC()}
                {:else}
                  {$LL.nas.guide.macStep4GuestA()}<strong>Guest</strong>{$LL.nas.guide.macStep4GuestB()}
                {/if}
              </span>
            </li>
          </ol>
        </div>
      {/if}

      <!-- Tab Content: Linux -->
      {#if activeOsTab === 'linux'}
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <span class="font-bold text-foreground uppercase tracking-wider">
              {$LL.nas.guide.linuxTitle()}
            </span>
            <Badge variant="info">dav://</Badge>
          </div>

          <div class="space-y-3 text-zinc-300">
            <!-- Nautilus / Files -->
            <div class="p-3 bg-card-sub border border-border rounded-lg space-y-1.5">
              <span class="font-bold text-foreground text-xs block">{$LL.nas.guide.nautilusTitle()}</span>
              <p class="text-[11px] text-muted">
                {$LL.nas.guide.linuxNautilusA()}<kbd class="px-1 py-0.5 rounded bg-black/60 border border-border font-mono">Ctrl + L</kbd>{$LL.nas.guide.linuxNautilusB()}<strong>Other Locations</strong>{$LL.nas.guide.linuxNautilusC()}<strong>Connect to Server</strong>{$LL.nas.guide.linuxNautilusD()}
              </p>
              <div class="flex items-center gap-2 p-2 bg-black/60 border border-border rounded font-mono text-xs">
                <code class="text-accent font-bold select-all">dav://{targetIp}:{targetPort}/</code>
                <button
                  type="button"
                  class="ml-auto text-muted hover:text-foreground cursor-pointer"
                  onclick={() => onCopy(`dav://${targetIp}:${targetPort}/`)}
                >
                  <Copy class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <!-- Command line gio mount -->
            <div class="p-3 bg-card-sub border border-border rounded-lg space-y-1.5">
              <span class="font-bold text-foreground text-xs block">{$LL.nas.guide.cliTitle()}</span>
              <div class="flex items-center gap-2 p-2 bg-black/60 border border-border rounded font-mono text-xs">
                <code class="text-emerald-400 select-all">gio mount dav://{targetIp}:{targetPort}/</code>
                <button
                  type="button"
                  class="ml-auto text-muted hover:text-foreground cursor-pointer"
                  onclick={() => onCopy(`gio mount dav://${targetIp}:${targetPort}/`)}
                >
                  <Copy class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      {/if}
    </div>
  </Card>
