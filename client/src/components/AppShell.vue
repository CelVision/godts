<template>
  <!-- ====================================================================
       NEO LOBBY DOSSIER MODE: PB.gif Backdrop + Kraft Folder + Printed Paper
       ==================================================================== -->
  <div
    v-if="isNeoUi && path !== '/dev'"
    class="neo-dossier-desk"
    :style="{ backgroundImage: `url('${pbBgUrl}')` }"
  >
    <div class="neo-dossier-folder-wrap">
      <div class="neo-dossier-folder-tab">{{ dossierPageMeta.folderTab }}</div>
      <div class="neo-dossier-folder-back" aria-hidden="true"></div>
      <div class="neo-dossier-stack-a" aria-hidden="true"></div>
      <div class="neo-dossier-stack-b" aria-hidden="true"></div>

      <!-- Brass Archival Eyelet & Red Twine on Left Folder Spine -->
      <svg class="neo-dossier-eyelet" viewBox="0 0 24 62" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
        <defs>
          <radialGradient id="neo-dossier-brass-grad" cx="35%" cy="30%" r="70%">
            <stop offset="0%" stop-color="#fef08a" />
            <stop offset="45%" stop-color="#ca8a04" />
            <stop offset="100%" stop-color="#713f12" />
          </radialGradient>
        </defs>
        <circle cx="12" cy="14" r="9" fill="url(#neo-dossier-brass-grad)" stroke="#422006" stroke-width="1" />
        <circle cx="12" cy="14" r="3.5" fill="#422006" />
        <path d="M12 18 C14 34, 8 46, 13 58" stroke="#991b1b" stroke-width="2" stroke-linecap="round" />
      </svg>

      <!-- Curled corner drop shadow -->
      <div class="neo-dossier-curl-shadow" aria-hidden="true"></div>

      <!-- Printed Report Sheet -->
      <article class="neo-dossier-paper" :class="{ 'is-subpage': path !== '/' }">
        <img
          class="neo-dossier-pencil-watermark"
          src="/assets/ui/dossier/crimsong_pencil.webp"
          alt=""
          aria-hidden="true"
        />

        <header class="neo-dossier-topbar">
          <div class="neo-dossier-topbar-head">
            <div class="flex items-center gap-2.5 flex-wrap">
              <a
                href="/"
                class="!text-[#1e1b18] hover:!no-underline flex items-center gap-2"
                @click.prevent="go('/')"
              >
                <strong style="font-family: var(--dossier-font-head); font-size: 19px; letter-spacing: 0.04em;">
                  ACFUN大逃杀 2D
                </strong>
              </a>
            </div>

            <div class="flex items-center gap-2 shrink-0 text-[12px]">
              <button
                v-if="path !== '/' && !user"
                type="button"
                class="neo-dossier-btn !h-7 !px-2 !text-[11px]"
                :class="{ '!bg-[#23201c] !text-[#f6f1e6]': path === '/register' }"
                @click="go('/register')"
              >
                注册
              </button>
              <button
                v-if="activeSession"
                type="button"
                class="neo-dossier-btn !h-7 !border-[#b91c1c] !text-[#991b1b] !bg-[#fef2f2]"
                @click="$emit('resume-game')"
              >
                回到游戏 ({{ formatAfkCountdown(activeSession.disconnectLeftSec) }})
              </button>
              <span class="hidden sm:inline font-mono tabular-nums text-[#4c463d]">{{ dossierClockStr }}</span>
              <button
                type="button"
                class="neo-dossier-btn !h-7 !px-2 !text-[11px]"
                title="切换回经典网页排版"
                @click="setUiTheme('classic')"
              >
                经典版
              </button>
              <div class="md:hidden">
                <button
                  type="button"
                  class="neo-dossier-btn !h-7 !px-2"
                  aria-label="展开导航菜单"
                  @click="mobileNavOpen = !mobileNavOpen"
                >
                  {{ mobileNavOpen ? '✕' : '☰' }}
                </button>
              </div>
            </div>
          </div>

          <nav class="hidden md:flex neo-dossier-nav" aria-label="主导航">
            <a href="/" class="neo-dossier-nav-tab" data-nav-tab="home" :class="{ 'is-active': path === '/' }" @click.prevent="go('/')">首页</a>
            <a href="/entry" class="neo-dossier-nav-tab" data-nav-tab="entry" :class="{ 'is-active': path === '/entry' }" @click.prevent="go('/entry')">进入游戏</a>
            <a href="/profile" class="neo-dossier-nav-tab" data-nav-tab="profile" :class="{ 'is-active': path === '/profile' }" @click.prevent="go('/profile')">账号资料</a>
            <a href="/messages" class="neo-dossier-nav-tab" data-nav-tab="messages" :class="{ 'is-active': path === '/messages' }" @click.prevent="go('/messages')">
              <span>站内信箱</span><span v-if="(unreadMessages ?? 0) > 0" class="neo-dossier-nav-badge">{{ (unreadMessages ?? 0) > 99 ? '99+' : unreadMessages }}</span>
            </a>

            <div class="drop">
              <a
                href="/map"
                class="neo-dossier-nav-tab"
                data-nav-tab="intel"
                :class="{ 'is-active': path === '/map' || path === '/news' || path === '/alive' }"
                @click.prevent="go('/map')"
              >
                <span>战场情报</span><span class="neo-dossier-nav-caret">▾</span>
              </a>
              <div class="dropdown-menu">
                <a href="/map" :class="{ 'is-active': path === '/map' }" @click.prevent="go('/map')">战场地图</a>
                <a href="/news" :class="{ 'is-active': path === '/news' }" @click.prevent="go('/news')">进行状况</a>
                <a href="/alive" :class="{ 'is-active': path === '/alive' }" @click.prevent="go('/alive')">当前幸存</a>
              </div>
            </div>

            <a href="/winner" class="neo-dossier-nav-tab" data-nav-tab="winner" :class="{ 'is-active': path === '/winner' }" @click.prevent="go('/winner')">历史优胜</a>
            <a href="/rank" class="neo-dossier-nav-tab" data-nav-tab="rank" :class="{ 'is-active': path === '/rank' }" @click.prevent="go('/rank')">排行榜</a>

            <div class="drop">
              <a
                href="/help/intro"
                class="neo-dossier-nav-tab"
                data-nav-tab="help"
                :class="{ 'is-active': path.startsWith('/help') }"
                @click.prevent="go('/help/intro')"
              >
                <span>游戏帮助</span><span class="neo-dossier-nav-caret">▾</span>
              </a>
              <div class="dropdown-menu">
                <a href="/help/intro" :class="{ 'is-active': path === '/help/intro' }" @click.prevent="go('/help/intro')">玩法介绍 / 社团操作</a>
                <a href="/help/mix" :class="{ 'is-active': path === '/help/mix' }" @click.prevent="go('/help/mix')">合成表一览</a>
                <a href="/help/map" :class="{ 'is-active': path === '/help/map' }" @click.prevent="go('/help/map')">地图百科与刷新</a>
                <a href="/help/npc" :class="{ 'is-active': path === '/help/npc' }" @click.prevent="go('/help/npc')">NPC 图鉴</a>
                <a href="/help/items" :class="{ 'is-active': path === '/help/items' }" @click.prevent="go('/help/items')">道具商店图鉴</a>
                <a href="/help/calculator" :class="{ 'is-active': path === '/help/calculator' }" @click.prevent="go('/help/calculator')">伤害计算器</a>
              </div>
            </div>

            <div class="drop">
              <a
                href="/vnworld"
                class="neo-dossier-nav-tab"
                data-nav-tab="vnworld"
                :class="{ 'is-active': path === '/vnworld' || path === '/record' }"
                @click.prevent="go('/vnworld')"
              >
                <span>幻想世界</span><span class="neo-dossier-nav-caret">▾</span>
              </a>
              <div class="dropdown-menu">
                <a href="/vnworld" :class="{ 'is-active': path === '/vnworld' }" @click.prevent="go('/vnworld')">空想梦境</a>
                <a href="/record" :class="{ 'is-active': path === '/record' }" @click.prevent="go('/record')">战局录像回放</a>
              </div>
            </div>

            <a href="/admin" class="neo-dossier-nav-tab" data-nav-tab="admin" :class="{ 'is-active': path === '/admin' }" @click.prevent="go('/admin')">游戏管理</a>
            <a
              v-if="user?.role === 'admin'"
              href="/dev"
              class="neo-dossier-nav-tab is-dev-tab"
              data-nav-tab="dev"
              @click.prevent="go('/dev')"
            >开发工坊</a>
          </nav>
        </header>

        <!-- Mobile Dossier Drawer -->
        <div
          v-if="mobileNavOpen"
          class="md:hidden mb-4 p-2.5 border border-[#23201c] bg-[#efeae0] grid grid-cols-3 gap-1.5"
        >
          <button type="button" class="neo-dossier-btn" @click="goMobile('/')">首页</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/entry')">进入游戏</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/profile')">账号资料</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/messages')">
            站内信箱{{ (unreadMessages ?? 0) > 0 ? ` (${unreadMessages})` : '' }}
          </button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/map')">战场地图</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/news')">进行状况</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/alive')">当前幸存</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/winner')">历史优胜</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/rank')">排行榜</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/help/intro')">游戏帮助</button>
          <button v-if="!user" type="button" class="neo-dossier-btn" @click="goMobile('/register')">账号注册</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/vnworld')">幻想世界</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/record')">录像回放</button>
          <button type="button" class="neo-dossier-btn" @click="goMobile('/admin')">游戏管理</button>
          <button v-if="user?.role === 'admin'" type="button" class="neo-dossier-btn" @click="goMobile('/dev')">开发工坊</button>
        </div>

        <main>
          <section v-if="path !== '/'" class="neo-dossier-subpage-hdr">
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2.5">
                <span class="neo-dossier-stamp">{{ dossierPageMeta.stamp }}</span>
                <span class="font-mono text-[11px] tracking-[0.12em] text-[#766d60]">{{ dossierPageMeta.code }}</span>
              </div>
              <h1 class="neo-dossier-subpage-title">{{ dossierPageMeta.title }}</h1>
              <p v-if="dossierPageMeta.subtitle" class="text-[12px] text-[#4d463c] m-0">{{ dossierPageMeta.subtitle }}</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button type="button" class="neo-dossier-btn" @click="go('/')">← 返回档案主页</button>
            </div>
          </section>
          <slot />
        </main>

        <footer class="neo-dossier-footer flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-1 max-w-[680px]">
            <div class="flex flex-wrap items-center gap-2 leading-relaxed">
              <a href="https://creativecommons.org/licenses/by-sa/3.0/" target="_blank" rel="noopener" class="shrink-0">
                <img :src="ccBadgeUrl" alt="CC BY-SA 3.0" style="height: 22px;" />
              </a>
              <span>
                ACFUN大逃杀或常磐大逃杀之源代码遵循 知识共享 署名-相同方式共享 3.0 协议；游戏背景、剧情及原创角色设定遵循 知识共享 署名-非商业性使用-相同方式共享 3.0 协议。
              </span>
            </div>
            <div class="text-[#766d60] flex flex-wrap gap-x-3 gap-y-1">
              <span>部分图像资源采用了 JewelSaviorFREE 免费素材</span>
              <a href="https://amarillonmc.github.io/Settings/" target="_blank" rel="noopener">世界观设定集 ↗</a>
              <a href="https://bbs.brdts.online/" target="_blank" rel="noopener">官方讨论区 ↗</a>
              <a href="https://bbs.brdts.online/?thread-2.htm" target="_blank" rel="noopener">常磐大逃杀鸣谢页面 ↗</a>
              <a href="https://afdian.com/@brdts" target="_blank" rel="noopener">无名机关爱发电 ↗</a>
            </div>
          </div>

          <div class="text-right font-mono text-[11px] text-[#4d463c] space-y-0.5 shrink-0">
            <div>DTS-2D by <a href="https://amarillonmc.github.io/" target="_blank" rel="noopener">无名机关</a></div>
            <div>生存游戏 - BRA简体版 V3.0.2</div>
            <div>BRU (Battle Royale Ultimate) V0.22</div>
          </div>
        </footer>
      </article>

      <!-- Curled Bottom-Right Corner Flap & Crease -->
      <div class="neo-dossier-curl-flap" aria-hidden="true"></div>
      <div class="neo-dossier-curl-crease" aria-hidden="true"></div>

      <!-- Stylized Real Wikipedia Canadian 1-Dollar Brass Loonie Coin (Bottom-Left) -->
      <img
        class="neo-dossier-loonie"
        src="/assets/ui/dossier/loonie_stylized.webp"
        alt=""
        aria-hidden="true"
      />

      <!-- Enlarged Vintage Black Lacquer & 14K Gold Fountain Pen (Bottom-Right) -->
      <svg class="neo-dossier-pen" viewBox="0 0 180 280" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
        <defs>
          <linearGradient id="neo-dossier-pen-barrel" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0%" stop-color="#0f0f12" />
            <stop offset="28%" stop-color="#2e3138" />
            <stop offset="46%" stop-color="#6b7280" />
            <stop offset="62%" stop-color="#141418" />
            <stop offset="100%" stop-color="#08080a" />
          </linearGradient>
          <linearGradient id="neo-dossier-pen-gold" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0%" stop-color="#855a14" />
            <stop offset="35%" stop-color="#fde68a" />
            <stop offset="65%" stop-color="#d49b28" />
            <stop offset="100%" stop-color="#6c450a" />
          </linearGradient>
        </defs>
        <g transform="translate(88, 12) rotate(3)">
          <path d="M0 0 L-11 28 L-8 36 L8 36 L11 28 Z" fill="url(#neo-dossier-pen-gold)" stroke="#5c3b07" stroke-width="1" />
          <path d="M-5 24 Q0 18 5 24 M-6 29 Q0 25 6 29" stroke="#78350f" stroke-width="0.8" opacity="0.65" />
          <line x1="0" y1="2" x2="0" y2="21" stroke="#451a03" stroke-width="1.2" />
          <circle cx="0" cy="21" r="2.2" fill="#451a03" />
          <path d="M-9.5 36 L-12.5 74 L12.5 74 L9.5 36 Z" fill="url(#neo-dossier-pen-barrel)" />
          <rect x="-13.5" y="72" width="27" height="5" rx="1.5" fill="url(#neo-dossier-pen-gold)" />
          <rect x="-13.5" y="79" width="27" height="3" rx="1" fill="url(#neo-dossier-pen-gold)" />
          <path d="M-13 82 L-14.5 224 C-14.5 242, -9 258, 0 262 C9 258, 14.5 242, 14.5 224 L13 82 Z" fill="url(#neo-dossier-pen-barrel)" />
          <rect x="-14" y="224" width="28" height="5" rx="1.5" fill="url(#neo-dossier-pen-gold)" />
          <path d="M12.5 112 L17 112 C18.5 112 19 114 19 117 L18.5 186 C18.5 190 16.5 193 15 193 C13.5 193 12.5 190 12.5 186 Z" fill="url(#neo-dossier-pen-gold)" stroke="#6c450a" stroke-width="0.7" />
          <circle cx="15.7" cy="188" r="2.6" fill="url(#neo-dossier-pen-gold)" />
          <line x1="-5" y1="88" x2="-6" y2="218" stroke="#ffffff" stroke-opacity="0.30" stroke-width="2.2" stroke-linecap="round" />
        </g>
      </svg>
    </div>
  </div>

  <!-- ====================================================================
       NEO SUBPAGES MODE: Sticky Frosted Tactical Topbar + Tokiwa Noir Shell
       ==================================================================== -->
  <div
    v-else-if="isNeoUi"
    class="w-full h-full overflow-y-auto neo-shell-bg flex flex-col justify-between pb-6"
    :style="{ backgroundImage: `url('${pbBgUrl}')` }"
  >
    <div>
      <header class="neo-topbar">
        <div class="max-w-[1280px] mx-auto px-3 md:px-5 py-2 flex items-center justify-between gap-3">
          <!-- Brand Emblem -->
          <a
            href="/"
            class="flex items-center gap-2.5 group shrink-0"
            @click.prevent="go('/')"
          >
            <img
              src="/assets/ui/banners/logo_dts2d.png"
              alt="ACFUN大逃杀2D"
              class="w-9 h-9 object-contain drop-shadow-[0_0_10px_rgba(94,234,212,0.28)] shrink-0"
            />
            <div class="leading-tight">
              <div class="text-[15px] font-extrabold tracking-wide text-slate-100 group-hover:text-teal-200 transition-colors whitespace-nowrap">
                ACFUN大逃杀 <span class="text-teal-300 font-mono text-xs">2D</span>
              </div>
              <div class="neo-eyebrow text-[9px] text-teal-300/75 hidden sm:block">ACFUN BATTLE ROYALE // 2D</div>
            </div>
          </a>

          <!-- Desktop Grouped Navigation Links -->
          <nav class="hidden md:flex items-center gap-1 text-[13px] min-w-0" aria-label="主导航">
            <a
              href="/"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
              :class="path === '/' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/')"
            >首页</a>

            <a
              href="/entry"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
              :class="path === '/entry' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/entry')"
            >进入游戏</a>

            <a
              href="/profile"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
              :class="path === '/profile' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/profile')"
            >账号资料</a>

            <a
              href="/messages"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
              :class="path === '/messages' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/messages')"
            >
              站内信箱<span v-if="(unreadMessages ?? 0) > 0" class="ml-1 px-1 bg-rose-700 text-white text-[10px] rounded-xs">{{ unreadMessages }}</span>
            </a>

            <div class="drop">
              <a
                href="/map"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
                :class="['/map', '/news', '/alive'].includes(path) ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
                @click.prevent="go('/map')"
              >战场情报 <span class="text-[10px] opacity-70">▾</span></a>
              <div class="dropdown-menu">
                <a href="/map" @click.prevent="go('/map')">战场地图</a>
                <a href="/news" @click.prevent="go('/news')">进行状况</a>
                <a href="/alive" @click.prevent="go('/alive')">当前幸存</a>
              </div>
            </div>

            <a
              href="/winner"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
              :class="path === '/winner' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/winner')"
            >历史优胜</a>

            <a
              href="/rank"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
              :class="path === '/rank' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/rank')"
            >排行榜</a>

            <div class="drop">
              <a
                href="/help/intro"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
                :class="path.startsWith('/help/') ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
                @click.prevent="go('/help/intro')"
              >游戏帮助 <span class="text-[10px] opacity-70">▾</span></a>
              <div class="dropdown-menu">
                <a href="/help/intro" @click.prevent="go('/help/intro')">玩法介绍 / 社团操作</a>
                <a href="/help/mix" @click.prevent="go('/help/mix')">合成表一览</a>
                <a href="/help/map" @click.prevent="go('/help/map')">地图百科与刷新</a>
                <a href="/help/npc" @click.prevent="go('/help/npc')">NPC 图鉴</a>
                <a href="/help/items" @click.prevent="go('/help/items')">道具商店图鉴</a>
                <a href="/help/calculator" @click.prevent="go('/help/calculator')">伤害计算器</a>
              </div>
            </div>

            <div class="drop">
              <a
                href="/vnworld"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
                :class="['/vnworld', '/record'].includes(path) ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
                @click.prevent="go('/vnworld')"
              >幻想世界 <span class="text-[10px] opacity-70">▾</span></a>
              <div class="dropdown-menu">
                <a href="/vnworld" @click.prevent="go('/vnworld')">空想梦境</a>
                <a href="/record" @click.prevent="go('/record')">战局录像回放</a>
              </div>
            </div>

            <a
              href="/admin"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap"
              :class="path === '/admin' ? 'bg-teal-500/20 text-teal-200 border border-teal-400/50' : 'text-slate-300 hover:text-teal-200 hover:bg-white/5'"
              @click.prevent="go('/admin')"
            >游戏管理</a>

            <a
              v-if="user?.role === 'admin'"
              href="/dev"
              class="inline-flex items-center px-2.5 py-1 rounded-xs font-medium transition-colors whitespace-nowrap text-amber-300"
              :class="path === '/dev' ? 'bg-amber-500/20 border border-amber-400/50' : 'hover:bg-white/5'"
              @click.prevent="go('/dev')"
            >开发工坊</a>
          </nav>

          <!-- Right Controls: AFK Resume Pill + Profile/Register + Theme Switcher + Mobile Hamburger -->
          <div class="flex items-center gap-2 shrink-0">
            <button
              v-if="activeSession"
              type="button"
              class="px-2.5 py-1 rounded-xs border border-emerald-400/75 bg-emerald-950/75 text-[#98fb98] text-xs font-bold flex items-center gap-1.5 hover:bg-emerald-900/70 transition-colors cursor-pointer"
              @click="$emit('resume-game')"
            >
              <span class="w-2 h-2 rounded-full bg-[#98fb98] animate-pulse"></span>
              <span>回到游戏</span>
              <span class="font-mono text-amber-200 hidden sm:inline">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</span>
            </button>

            <a
              v-if="!user"
              href="/register"
              class="hidden sm:inline-flex px-2.5 py-1 rounded-xs text-xs font-medium border border-teal-400/40 text-teal-200 hover:bg-teal-950/50 transition-colors"
              :class="{ 'bg-teal-500/25 border-teal-300': path === '/register' }"
              @click.prevent="go('/register')"
            >注册</a>

            <div
              class="inline-flex items-center p-0.5 rounded-xs border border-teal-400/30 bg-[#070b13]/90 text-[11px]"
              title="切换界面风格（可随时切回旧版经典布局）"
            >
              <button
                type="button"
                class="px-2 py-0.5 rounded-xs font-bold transition-colors cursor-pointer bg-teal-500/25 text-teal-200 border border-teal-400/45"
                @click="setUiTheme('neo')"
              >新版UI</button>
              <button
                type="button"
                class="px-2 py-0.5 rounded-xs text-slate-300 hover:text-slate-100 transition-colors cursor-pointer"
                @click="setUiTheme('classic')"
              >经典</button>
            </div>

            <button
              type="button"
              class="md:hidden px-2 py-1 rounded-xs border border-teal-400/40 text-teal-200 text-xs font-bold cursor-pointer"
              aria-label="展开导航菜单"
              @click="mobileNavOpen = !mobileNavOpen"
            >
              {{ mobileNavOpen ? '✕' : '☰' }}
            </button>
          </div>
        </div>

        <!-- Mobile Slide-Down Drawer (< md) -->
        <div
          v-if="mobileNavOpen"
          class="md:hidden border-t border-teal-400/20 bg-[#070b13]/96 px-3 py-3 space-y-2.5 text-xs"
        >
          <div class="grid grid-cols-3 gap-1.5">
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/')">首页</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/entry')">进入游戏</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/profile')">账号资料</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/messages')">站内信箱</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/map')">战场地图</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/news')">进行状况</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/alive')">当前幸存</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/winner')">历史优胜</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/rank')">排行榜</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/help/intro')">游戏帮助</button>
            <button v-if="!user" type="button" class="dts-classic-btn py-1.5" @click="goMobile('/register')">账号注册</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/vnworld')">幻想世界</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/record')">录像回放</button>
            <button type="button" class="dts-classic-btn py-1.5" @click="goMobile('/admin')">游戏管理</button>
            <button v-if="user?.role === 'admin'" type="button" class="dts-classic-btn py-1.5 !text-amber-300" @click="goMobile('/dev')">开发工坊</button>
          </div>
        </div>
      </header>

      <main class="w-full max-w-[1200px] mx-auto px-3 md:px-5 pt-5 pb-4">
        <slot />
      </main>
    </div>

    <footer class="mt-8 pt-4 text-center text-[12px] text-slate-400 border-t border-teal-500/15 max-w-[1140px] w-full mx-auto px-4">
      <div class="flex flex-col items-center gap-1.5 leading-relaxed">
        <div>
          <a href="https://creativecommons.org/licenses/by-sa/4.0/" target="_blank" rel="noopener">
            <img
              :src="ccBadgeUrl"
              alt="CC BY-SA 4.0"
              class="inline-block align-middle mr-2 opacity-90"
              style="height: 20px;"
            />
          </a>
          <span>
            Powered by ACFUN大逃杀2D · PHPDTS-2D |
            Developed by <span class="text-amber-300 font-medium">无名机关</span> |
            Based on <span class="text-rose-300">BRA V3.0.2</span> &amp; <span class="text-rose-300">BRU V0.22</span>
          </span>
        </div>
        <div class="text-slate-500 text-[11px]">
          部分图像资源采用了 JewelSaviorFREE 素材 | 当前前端：Vue 3 + PixiJS 2D 实时版 · ACFUN大逃杀2D 战术终端 UI
        </div>
      </div>
    </footer>
  </div>

  <!-- ====================================================================
       CLASSIC MODE: Preserved Original PHPDTS Portal Layout & Nav Bar
       ==================================================================== -->
  <div
    v-else
    class="w-full h-full overflow-y-auto dts-shell-bg flex flex-col justify-between pb-6"
    :style="{ backgroundImage: `url('${pbBgUrl}')` }"
  >
    <div>
      <!-- Classic header.htm Title + headlink.htm Navigation Bar -->
      <header id="header">
        <div class="title">
          ACFUN 大 逃 杀 2D
        </div>

        <nav class="headerlink" aria-label="主导航">
          <a href="/" :class="{ 'is-active': path === '/' }" @click.prevent="go('/')">
            &gt;&gt;首页
          </a>

          <a href="/entry" :class="{ 'is-active': path === '/entry' }" @click.prevent="go('/entry')">
            &gt;&gt;进入游戏
          </a>

          <a href="/profile" :class="{ 'is-active': path === '/profile' }" @click.prevent="go('/profile')">
            &gt;&gt;账号资料
          </a>

          <a href="/messages" :class="{ 'is-active': path === '/messages' }" @click.prevent="go('/messages')">
            &gt;&gt;站内信箱{{ (unreadMessages ?? 0) > 0 ? ` (${unreadMessages})` : '' }}
          </a>

          <div class="drop">
            <a
              href="/map"
              :class="{ 'is-active': path === '/map' || path === '/news' || path === '/alive' }"
              @click.prevent="go('/map')"
            >
              &gt;&gt;战场情报
            </a>
            <div class="dropdown-menu">
              <a href="/map" @click.prevent="go('/map')">&gt;&gt;战场地图</a>
              <a href="/news" @click.prevent="go('/news')">&gt;&gt;进行状况</a>
              <a href="/alive" @click.prevent="go('/alive')">&gt;&gt;当前幸存</a>
            </div>
          </div>

          <a href="/winner" :class="{ 'is-active': path === '/winner' }" @click.prevent="go('/winner')">
            &gt;&gt;历史优胜
          </a>
          <a href="/rank" :class="{ 'is-active': path === '/rank' }" @click.prevent="go('/rank')">
            &gt;&gt;排行榜
          </a>

          <div class="drop">
            <a
              href="/help/intro"
              :class="{ 'is-active': path.startsWith('/help/') }"
              @click.prevent="go('/help/intro')"
            >
              &gt;&gt;游戏帮助
            </a>
            <div class="dropdown-menu">
              <a href="/help/intro" @click.prevent="go('/help/intro')">&gt;&gt;玩法介绍 / 社团操作</a>
              <a href="/help/mix" @click.prevent="go('/help/mix')">&gt;&gt;合成表一览</a>
              <a href="/help/map" @click.prevent="go('/help/map')">&gt;&gt;地图百科与刷新</a>
              <a href="/help/npc" @click.prevent="go('/help/npc')">&gt;&gt;NPC 图鉴</a>
              <a href="/help/items" @click.prevent="go('/help/items')">&gt;&gt;道具商店图鉴</a>
              <a href="/help/calculator" @click.prevent="go('/help/calculator')">&gt;&gt;伤害计算器</a>
            </div>
          </div>

          <div class="drop">
            <a
              href="/vnworld"
              :class="{ 'is-active': path === '/vnworld' || path === '/record' }"
              @click.prevent="go('/vnworld')"
            >
              &gt;&gt;幻想世界
            </a>
            <div class="dropdown-menu">
              <a href="/vnworld" @click.prevent="go('/vnworld')">&gt;&gt;空想梦境</a>
              <a href="/record" @click.prevent="go('/record')">&gt;&gt;战局录像回放</a>
            </div>
          </div>

          <a href="/admin" :class="{ 'is-active': path === '/admin' }" @click.prevent="go('/admin')">
            &gt;&gt;游戏管理
          </a>

          <a
            v-if="user?.role === 'admin'"
            href="/dev"
            class="text-amber-300"
            :class="{ 'is-active': path === '/dev' }"
            @click.prevent="go('/dev')"
          >
            &gt;&gt;开发工坊
          </a>

          <a
            v-if="activeSession"
            href="/game"
            class="!text-[#98fb98] !font-bold !border !border-[#98fb98]/70 !bg-[#12261c] px-1.5"
            @click.prevent="$emit('resume-game')"
          >
            &gt;&gt;回到游戏 [{{ activeSession.roomName }} · 挂机 {{ formatAfkCountdown(activeSession.disconnectLeftSec) }}]
          </a>

          <a
            v-if="!user"
            href="/register"
            :class="{ 'is-active': path === '/register' }"
            @click.prevent="go('/register')"
          >
            &gt;&gt;账号注册
          </a>

          <a href="https://bbs.brdts.online/" target="_blank" rel="noopener">&gt;&gt;官方讨论区</a>
          <a href="https://bbs.brdts.online/?thread-2.htm" target="_blank" rel="noopener">&gt;&gt;鸣谢名单</a>
          <button
            type="button"
            class="ml-1 px-1.5 py-0.2 border border-teal-500/50 bg-[#0c1d1f] text-teal-200 text-[11px] font-bold hover:border-teal-300 cursor-pointer"
            title="切换新版战术终端风格 UI"
            @click="setUiTheme('neo')"
          >✦ 切换新版UI</button>
        </nav>
      </header>

      <!-- Main Route View Slot -->
      <main class="px-2 md:px-4 mt-1">
        <slot />
      </main>
    </div>

    <!-- Classic footer.htm -->
    <footer class="mt-8 pt-3 text-center text-[12px] text-[#bbb]">
      <hr class="mx-auto mb-3 border-0 border-t border-[#444]" style="width: 82%; max-width: 960px;">
      <div class="flex flex-col items-center gap-1 leading-relaxed">
        <div>
          <a href="https://creativecommons.org/licenses/by-sa/4.0/" target="_blank" rel="noopener">
            <img
              :src="ccBadgeUrl"
              alt="CC BY-SA 4.0"
              class="inline-block align-middle mr-2"
              style="height: 20px;"
            />
          </a>
          <span>
            Powered by ACFUN大逃杀2D · PHPDTS-2D |
            Developed by <span class="yellow">无名机关</span> |
            Based on <span class="red">BRA V3.0.2</span> &amp; <span class="red">BRU V0.22</span>
          </span>
        </div>
        <div class="grey">
          部分图像资源采用了 JewelSaviorFREE 素材 | 当前前端形态：Vue 3 + PixiJS 2D 实时版
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { navigateTo, type AppRoutePath } from '../router';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import { isNeoUi, setUiTheme } from '../game/uiTheme';
import type { AuthUser } from '../game/types';

const pbBgUrl = '/img/PB.gif';
const ccBadgeUrl = '/img/cc-by-sa.png';
const mobileNavOpen = ref(false);
const nowTs = ref(Date.now());
let clockTimer: number | null = null;

const dossierClockStr = computed(() => {
  const d = new Date(nowTs.value);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getMonth() + 1}月${d.getDate()}日 ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
});

onMounted(() => {
  clockTimer = window.setInterval(() => {
    nowTs.value = Date.now();
  }, 1000);
});

onBeforeUnmount(() => {
  if (clockTimer !== null) clearInterval(clockTimer);
});

const props = defineProps<{
  path: AppRoutePath;
  user: AuthUser | null;
  unreadMessages?: number;
  activeSession?: ActiveBattleSession | null;
}>();

interface DossierPageMeta {
  folderTab: string;
  stamp: string;
  code: string;
  title: string;
  subtitle: string;
}

const DOSSIER_PAGE_META_MAP: Record<AppRoutePath, DossierPageMeta> = {
  '/': {
    folderTab: 'CASE FILE // TS-104B6',
    stamp: '号外简报',
    code: 'CASE FILE // TS-104B6',
    title: 'ACFUN大逃杀 2D',
    subtitle: '',
  },
  '/game': {
    folderTab: 'LIVE ARENA // TS-104B6',
    stamp: '实时战场',
    code: 'LIVE ARENA',
    title: '实时战场',
    subtitle: '',
  },
  '/entry': {
    folderTab: 'DEPLOYMENT // VALID-01',
    stamp: '入场登记',
    code: 'VALID // DEPLOYMENT ORDER',
    title: '参战身份登记与配给核验',
    subtitle: '',
  },
  '/register': {
    folderTab: 'ENROLLMENT // NEW AGENT',
    stamp: '特使注册',
    code: 'ACCESS // REGISTER',
    title: '新参展者账号注册',
    subtitle: '',
  },
  '/profile': {
    folderTab: 'DOSSIER // ACCOUNT',
    stamp: '账号资料',
    code: 'PROFILE // ACCOUNT RECORD',
    title: '账号资料、头衔与成就墙',
    subtitle: '',
  },
  '/map': {
    folderTab: 'INTEL // BATTLEFIELD',
    stamp: '战场情报',
    code: 'INTEL // MAP GRID',
    title: '虚拟幻境 · 实时地图封禁与分布状态',
    subtitle: '',
  },
  '/news': {
    folderTab: 'INTEL // BATTLEFIELD',
    stamp: '战场情报',
    code: 'INTEL // TELEGRAPH FEED',
    title: '进行状况 · 战局事件与禁区速报',
    subtitle: '',
  },
  '/alive': {
    folderTab: 'INTEL // BATTLEFIELD',
    stamp: '战场情报',
    code: 'INTEL // SURVIVOR ROSTER',
    title: '当前幸存者名单',
    subtitle: '',
  },
  '/winner': {
    folderTab: 'ARCHIVE // HALL OF FAME',
    stamp: '历史优胜',
    code: 'HALL OF FAME // WINNER ARCHIVE',
    title: '历史优胜者与终局档案',
    subtitle: '',
  },
  '/rank': {
    folderTab: 'LEDGER // RANKINGS',
    stamp: '排行榜',
    code: 'LEADERBOARD // RANKINGS',
    title: '全服参展者排行榜',
    subtitle: '',
  },
  '/messages': {
    folderTab: 'DISPATCH // INBOX',
    stamp: '站内信箱',
    code: 'COMMS // MAILBOX',
    title: '站内信箱 · 系统邮件与私信',
    subtitle: '',
  },
  '/help/intro': {
    folderTab: 'FIELD MANUAL // HANDBOOK',
    stamp: '调查员手册',
    code: 'FIELD MANUAL // GUIDE',
    title: '常磐调查员手册与规则百科',
    subtitle: '2D 实时操纵指南、合成配方、区域刷物、NPC 图鉴与伤害计算',
  },
  '/help/mix': {
    folderTab: 'FIELD MANUAL // HANDBOOK',
    stamp: '调查员手册',
    code: 'FIELD MANUAL // GUIDE',
    title: '常磐调查员手册与规则百科',
    subtitle: '2D 实时操纵指南、合成配方、区域刷物、NPC 图鉴与伤害计算',
  },
  '/help/map': {
    folderTab: 'FIELD MANUAL // HANDBOOK',
    stamp: '调查员手册',
    code: 'FIELD MANUAL // GUIDE',
    title: '常磐调查员手册与规则百科',
    subtitle: '2D 实时操纵指南、合成配方、区域刷物、NPC 图鉴与伤害计算',
  },
  '/help/npc': {
    folderTab: 'FIELD MANUAL // HANDBOOK',
    stamp: '调查员手册',
    code: 'FIELD MANUAL // GUIDE',
    title: '常磐调查员手册与规则百科',
    subtitle: '2D 实时操纵指南、合成配方、区域刷物、NPC 图鉴与伤害计算',
  },
  '/help/items': {
    folderTab: 'FIELD MANUAL // HANDBOOK',
    stamp: '调查员手册',
    code: 'FIELD MANUAL // GUIDE',
    title: '常磐调查员手册与规则百科',
    subtitle: '2D 实时操纵指南、合成配方、区域刷物、NPC 图鉴与伤害计算',
  },
  '/help/calculator': {
    folderTab: 'FIELD MANUAL // HANDBOOK',
    stamp: '调查员手册',
    code: 'FIELD MANUAL // GUIDE',
    title: '常磐调查员手册与规则百科',
    subtitle: '2D 实时操纵指南、合成配方、区域刷物、NPC 图鉴与伤害计算',
  },
  '/vnworld': {
    folderTab: 'ANNEX // VN WORLD',
    stamp: '幻想世界',
    code: 'ANNEX // VN WORLD',
    title: '虚拟幻境 · 空想梦境附卷',
    subtitle: '',
  },
  '/record': {
    folderTab: 'ANNEX // REPLAY LOG',
    stamp: '录像档案',
    code: 'ARCHIVE // REPLAYS',
    title: '战局录像回放档案馆',
    subtitle: '',
  },
  '/admin': {
    folderTab: 'CLEARANCE // ADMIN OPS',
    stamp: '管理权限',
    code: 'ADMIN // CONTROL PANEL',
    title: 'ACFUN大逃杀 2D · 管理员控制台',
    subtitle: '公告广播、房间禁区调度、账号权限与中央物品图鉴诊断',
  },
  '/dev': {
    folderTab: 'DEV STUDIO',
    stamp: '开发工坊',
    code: 'DEV STUDIO',
    title: '开发者工坊',
    subtitle: '',
  },
};

const dossierPageMeta = computed<DossierPageMeta>(() => DOSSIER_PAGE_META_MAP[props.path] ?? DOSSIER_PAGE_META_MAP['/']);

defineEmits<{
  (e: 'resume-game'): void;
}>();

function go(target: AppRoutePath): void {
  mobileNavOpen.value = false;
  navigateTo(target);
}

function goMobile(target: AppRoutePath): void {
  mobileNavOpen.value = false;
  navigateTo(target);
}
</script>
