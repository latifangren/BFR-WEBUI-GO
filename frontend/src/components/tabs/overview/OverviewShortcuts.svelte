<script lang="ts">
  import { onMount } from 'svelte'
  import { Activity, Plus, Globe, Trash2, Edit3 } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import Modal from '../../ui/Modal.svelte'
  import Input from '../../ui/Input.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import {
    type ShortcutItem,
    formatUrlDomain,
    isImageUrl,
    isEmoji,
  } from './overviewUtils'

  let shortcuts = $state<ShortcutItem[]>([])
  let isLoadingShortcuts = $state(false)
  let showAddShortcutModal = $state(false)
  let shortcutForm = $state({
    id: '',
    title: '',
    url: '',
    icon_url: '',
    description: '',
  })

  onMount(() => {
    fetchShortcuts()
  })

  async function fetchShortcuts() {
    try {
      isLoadingShortcuts = true
      const res = await api.get<ShortcutItem[] | { shortcuts: ShortcutItem[] }>('/api/shortcuts/list')
      if (Array.isArray(res)) {
        shortcuts = res
      } else if (res && Array.isArray((res as { shortcuts: ShortcutItem[] }).shortcuts)) {
        shortcuts = (res as { shortcuts: ShortcutItem[] }).shortcuts
      } else {
        shortcuts = []
      }
    } catch (e) {
      console.error('Failed to fetch shortcuts:', e)
    } finally {
      isLoadingShortcuts = false
    }
  }

  function openAddModal() {
    shortcutForm = { id: '', title: '', url: '', icon_url: '', description: '' }
    showAddShortcutModal = true
  }

  function openEditModal(item: ShortcutItem, e: MouseEvent) {
    e.stopPropagation()
    e.preventDefault()
    shortcutForm = {
      id: item.id,
      title: item.title || item.name || '',
      url: item.url,
      icon_url: item.icon_url || item.icon || '',
      description: item.description || '',
    }
    showAddShortcutModal = true
  }

  async function saveShortcut() {
    if (!shortcutForm.title.trim() || !shortcutForm.url.trim()) return
    try {
      let targetUrl = shortcutForm.url.trim()
      if (!/^https?:\/\//i.test(targetUrl)) {
        targetUrl = 'http://' + targetUrl
      }
      const payload = {
        id: shortcutForm.id || undefined,
        title: shortcutForm.title.trim(),
        url: targetUrl,
        icon_url: shortcutForm.icon_url.trim(),
      }
      const res = await api.post<{ success: boolean; shortcuts: ShortcutItem[] }>('/api/shortcuts/save', payload)
      if (res && Array.isArray(res.shortcuts)) {
        shortcuts = res.shortcuts
      } else {
        await fetchShortcuts()
      }
      showAddShortcutModal = false
      shortcutForm = { id: '', title: '', url: '', icon_url: '', description: '' }
    } catch (e) {
      console.error('Failed to save shortcut:', e)
    }
  }

  async function deleteShortcut(id: string, e: MouseEvent) {
    e.stopPropagation()
    e.preventDefault()
    if (!confirm($LL.overview.shortcuts.deleteConfirm())) return
    try {
      const res = await api.post<{ success: boolean; shortcuts: ShortcutItem[] }>('/api/shortcuts/delete', { id })
      if (res && Array.isArray(res.shortcuts)) {
        shortcuts = res.shortcuts
      } else {
        await fetchShortcuts()
      }
    } catch (e) {
      console.error('Failed to delete shortcut:', e)
    }
  }
</script>

<!-- Application Shortcuts (CasaOS Style) -->
<Card title={$LL.overview.shortcuts.title()}>
  {#snippet action()}
    <Button
      variant="secondary"
      size="sm"
      onclick={openAddModal}
      title={$LL.overview.shortcuts.addTitle()}
    >
      <Plus class="w-3.5 h-3.5 mr-1" />
      <span>{$LL.overview.shortcuts.add()}</span>
    </Button>
  {/snippet}

  {#if isLoadingShortcuts && shortcuts.length === 0}
    <div class="p-8 text-center text-xs font-mono text-muted">
      <Activity class="w-5 h-5 animate-spin mx-auto mb-2 text-accent" />
      {$LL.overview.shortcuts.loading()}
    </div>
  {:else if shortcuts.length === 0}
    <div class="p-6 text-center border-2 border-dashed border-border rounded-lg space-y-3 font-mono">
      <div class="w-10 h-10 rounded-full bg-card-sub border border-border flex items-center justify-center mx-auto text-muted">
        <Globe class="w-5 h-5 text-accent" />
      </div>
      <div>
        <h4 class="text-xs font-bold uppercase text-foreground">{$LL.overview.shortcuts.emptyTitle()}</h4>
        <p class="text-[11px] text-muted max-w-sm mx-auto mt-1">
          {$LL.overview.shortcuts.emptyBody()}
        </p>
      </div>
      <Button variant="primary" size="sm" onclick={openAddModal}>
        <Plus class="w-3.5 h-3.5 mr-1" />
        <span>{$LL.overview.shortcuts.addFirst()}</span>
      </Button>
    </div>
  {:else}
    <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-3 font-mono">
      {#each shortcuts as item}
        <div class="neo-card bg-card p-3 rounded flex flex-col justify-between items-center text-center relative group hover:border-accent transition-all h-36">
          <!-- Edit / Delete Floating Controls -->
          <div class="absolute top-1.5 right-1.5 flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity bg-card-sub/90 rounded p-0.5 border border-border z-10 shadow-sm">
            <button
              type="button"
              class="p-1 text-muted hover:text-foreground cursor-pointer transition-colors"
              title={$LL.overview.shortcuts.editTitle()}
              onclick={(e) => openEditModal(item, e)}
            >
              <Edit3 class="w-3 h-3" />
            </button>
            <button
              type="button"
              class="p-1 text-muted hover:text-red-400 cursor-pointer transition-colors"
              title={$LL.overview.shortcuts.deleteTitle()}
              onclick={(e) => deleteShortcut(item.id, e)}
            >
              <Trash2 class="w-3 h-3" />
            </button>
          </div>

          <!-- Clickable Link Surface -->
          <a
            href={item.url}
            target="_blank"
            rel="noopener noreferrer"
            class="flex flex-col items-center justify-center flex-1 w-full gap-2 cursor-pointer pt-1"
          >
            {#if isImageUrl(item.icon_url || item.icon)}
              <img
                src={item.icon_url || item.icon}
                alt={item.title || item.name}
                class="w-10 h-10 object-contain rounded p-1 bg-card-sub border border-border"
              />
            {:else if isEmoji(item.icon_url || item.icon)}
              <div class="w-10 h-10 rounded bg-card-sub border border-border flex items-center justify-center text-xl">
                {item.icon_url || item.icon}
              </div>
            {:else}
              <div class="w-10 h-10 rounded bg-card-sub border border-border flex items-center justify-center text-accent">
                <Globe class="w-5 h-5" />
              </div>
            {/if}

            <div class="w-full">
              <span class="text-xs font-bold text-foreground truncate block group-hover:text-accent transition-colors">
                {item.title || item.name || $LL.overview.shortcuts.fallbackName()}
              </span>
              <span class="text-[10px] text-muted truncate block">
                {formatUrlDomain(item.url)}
              </span>
            </div>
          </a>
        </div>
      {/each}
    </div>
  {/if}
</Card>

<!-- Add / Edit Shortcut Modal -->
<Modal
  open={showAddShortcutModal}
  title={shortcutForm.id ? $LL.overview.shortcuts.editTitle() : $LL.overview.shortcutModal.addTitle()}
  onclose={() => (showAddShortcutModal = false)}
  class="!max-w-md"
>
  <form onsubmit={(e) => { e.preventDefault(); saveShortcut(); }} class="space-y-3 font-mono text-xs">
    <Input
      label={$LL.overview.shortcutModal.nameLabel()}
      placeholder={$LL.overview.shortcutModal.namePlaceholder()}
      bind:value={shortcutForm.title}
    />

    <Input
      label={$LL.overview.shortcutModal.urlLabel()}
      placeholder={$LL.overview.shortcutModal.urlPlaceholder()}
      bind:value={shortcutForm.url}
    />

    <Input
      label={$LL.overview.shortcutModal.iconLabel()}
      placeholder={$LL.overview.shortcutModal.iconPlaceholder()}
      bind:value={shortcutForm.icon_url}
    />

    <!-- Quick Emoji Presets -->
    <div class="space-y-1">
      <span class="text-[10px] font-bold text-muted uppercase block">{$LL.overview.shortcutModal.quickPresets()}</span>
      <div class="flex items-center gap-1.5 flex-wrap">
        {#each ['🌐', '🛡️', '⚙️', '📊', '📡', '🚀', '⚡', '💻', '📁', '🏠'] as emoji}
          <button
            type="button"
            class="w-7 h-7 rounded bg-card-sub border border-border hover:border-accent flex items-center justify-center text-sm cursor-pointer transition-colors"
            onclick={() => (shortcutForm.icon_url = emoji)}
          >
            {emoji}
          </button>
        {/each}
      </div>
    </div>
  </form>

  {#snippet footer()}
    <Button
      variant="secondary"
      size="sm"
      onclick={() => (showAddShortcutModal = false)}
    >
      {$LL.common.cancel()}
    </Button>
    <Button
      variant="primary"
      size="sm"
      disabled={!shortcutForm.title.trim() || !shortcutForm.url.trim()}
      onclick={saveShortcut}
    >
      {shortcutForm.id ? $LL.overview.shortcutModal.saveChanges() : $LL.overview.shortcuts.add()}
    </Button>
  {/snippet}
</Modal>
