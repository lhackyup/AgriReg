<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'

const {
  authError,
  authSuccess,
  changeLanguage,
  currentLang,
  farms,
  login,
  loginAsDemo,
  loginEmail,
  loginPassword,
  register,
  registerEmail,
  registerPassword,
  registerPhone,
  registerRole,
  selfRegistrationEnabled,
  showLandingPage,
  showRegisterForm,
  t,
  treatments,
  users
} = inject('agrireg')
</script>

<template>
  <div v-if="showLandingPage" class="landing-wrapper text-[#ECFDF5] min-h-screen font-sans overflow-x-hidden pb-20">
    <!-- Navigation -->
    <header class="max-w-[1200px] mx-auto flex justify-between items-center py-6 px-5">
      <div class="flex items-center gap-2.5">
        <svg viewBox="0 0 40 40" width="36" height="36" style="color: var(--secondary); fill: none;">
          <circle cx="20" cy="15" r="8" fill="#DCFCE7" opacity="0.25" />
          <path d="M 28,12 C 28,12 34,10 32,4 C 32,4 26,6 28,12 Z" fill="#86EFAC" />
          <path d="M 8,24 L 20,24 L 20,16 L 32,16 L 32,24 L 34,24" stroke="white" stroke-width="2" stroke-linecap="round" />
          <path d="M 20,16 L 24,8 L 30,8 L 32,16" stroke="white" stroke-width="2" stroke-linecap="round" />
          <circle cx="28" cy="28" r="7" stroke="white" stroke-width="2" fill="#14532D" />
          <circle cx="28" cy="28" r="2" fill="white" />
          <circle cx="12" cy="29" r="4" stroke="white" stroke-width="2" fill="#14532D" />
          <circle cx="12" cy="29" r="1.5" fill="white" />
          <line x1="14" y1="24" x2="14" y2="14" stroke="white" stroke-width="2" />
        </svg>
        <span class="text-[22px] font-bold text-white">AgriReg</span>
      </div>
      
      <div class="flex items-center gap-4">
        <Button variant="outline" size="sm" class="bg-white/10 text-white border-white/20 hover:bg-white/20 hover:text-white" @click="changeLanguage(currentLang === 'it' ? 'en' : 'it')">
          {{ currentLang === 'it' ? '🇬🇧 English' : '🇮🇹 Italiano' }}
        </Button>
        <Button variant="accent" size="sm" @click="showLandingPage = false; showRegisterForm = false;">
          {{ currentLang === 'it' ? 'Accedi' : 'Login' }}
        </Button>
      </div>
    </header>

    <!-- Hero Section -->
    <section class="max-w-[1000px] mx-auto mt-14 mb-10 text-center px-5">
      <Badge variant="secondary" class="mb-5 bg-[#16A34A]/20 text-[#DCFCE7] border-[#16A34A]/40 px-4 py-1.5 text-xs uppercase tracking-wider">
        {{ currentLang === 'it' ? 'Quaderno di Campagna Digitale Conformità UE' : 'Digital Farm Register - EU Compliant' }}
      </Badge>
      <h1 class="text-[clamp(32px,5vw,52px)] font-extrabold leading-[1.15] tracking-tight mb-5 text-white">
        {{ currentLang === 'it' ? 'Il tuo registro agricolo digitale, in totale autonomia.' : 'Your digital farm register, fully autonomous.' }}
      </h1>
      <p class="text-[clamp(16px,2.5vw,19px)] text-[#DCFCE7]/80 max-w-[720px] mx-auto mb-9 leading-relaxed">
        {{ currentLang === 'it' 
          ? 'Conforme ai Regolamenti CE 1107/2009 e UE 2023/564. Installabile sul tuo server aziendale o cloud in un click. Nessun costo ricorrente per API esterne di fitofarmaci.' 
          : 'Fully compliant with EC 1107/2009 and EU 2023/564 regulations. Install on your local hardware or cloud. Built-in direct synchronization with Ministry Open Data.' 
        }}
      </p>
      
      <div class="flex flex-wrap justify-center gap-4 mb-12">
        <Button v-if="selfRegistrationEnabled" variant="accent" size="lg" @click="showLandingPage = false; showRegisterForm = true;">
          {{ currentLang === 'it' ? 'Registrati e Inizia Ora' : 'Register and Start Now' }}
        </Button>
        <Button :variant="selfRegistrationEnabled ? 'outline' : 'accent'" size="lg" :class="selfRegistrationEnabled ? 'bg-white/10 text-white border-white/25 hover:bg-white/20 hover:text-white' : ''" @click="showLandingPage = false; showRegisterForm = false;">
          {{ currentLang === 'it' ? 'Accedi all\'Applicazione' : 'Login to Application' }}
        </Button>
      </div>
    </section>

    <!-- Features Grid -->
    <section style="max-width: 1100px; margin: 40px auto; padding: 0 20px;">
      <h2 style="text-align: center; font-size: 28px; margin-bottom: 40px; color: white;">
        {{ currentLang === 'it' ? 'Progettato per semplificare gli adempimenti legali' : 'Designed for legal compliance simplicity' }}
      </h2>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
        <!-- Card 1 -->
        <Card class="bg-white/5 border-white/10 p-6 text-white">
          <div class="bg-[#16A34A]/20 w-11 h-11 flex items-center justify-center rounded-lg mb-4">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="#86EFAC" stroke-width="2" fill="none"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
          </div>
          <h3 class="text-lg font-semibold mb-2 text-white">{{ currentLang === 'it' ? 'Conformità Ufficiale' : 'Official Compliance' }}</h3>
          <p class="text-sm text-[#DCFCE7]/75 leading-relaxed">
            {{ currentLang === 'it' ? 'Esporta registri in formato PDF ed elettronico JSON pronti per essere esibiti durante le ispezioni ufficiali della ASL.' : 'Export fully formatted PDF and JSON registers compliant with official state inspector requirements.' }}
          </p>
        </Card>
        <!-- Card 2 -->
        <Card class="bg-white/5 border-white/10 p-6 text-white">
          <div class="bg-[#16A34A]/20 w-11 h-11 flex items-center justify-center rounded-lg mb-4">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="#86EFAC" stroke-width="2" fill="none"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
          </div>
          <h3 class="text-lg font-semibold mb-2 text-white">{{ currentLang === 'it' ? 'Scanner Barcode Smart' : 'Smart Barcode Scanner' }}</h3>
          <p class="text-sm text-[#DCFCE7]/75 leading-relaxed">
            {{ currentLang === 'it' ? 'Inquadra il codice a barre delle bottiglie di fitofarmaco con la fotocamera del telefono per popolare istantaneamente la scheda acquisto.' : 'Scan pesticide bottle barcodes using your smartphone camera to fetch chemical details instantly.' }}
          </p>
        </Card>
        <!-- Card 3 -->
        <Card class="bg-white/5 border-white/10 p-6 text-white">
          <div class="bg-[#16A34A]/20 w-11 h-11 flex items-center justify-center rounded-lg mb-4">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="#86EFAC" stroke-width="2" fill="none"><path d="M12 2v20M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/></svg>
          </div>
          <h3 class="text-lg font-semibold mb-2 text-white">{{ currentLang === 'it' ? 'Zero Costi per Dati' : 'Zero Commercial API Costs' }}</h3>
          <p class="text-sm text-[#DCFCE7]/75 leading-relaxed">
            {{ currentLang === 'it' ? 'L\'applicazione sincronizza direttamente l\'intero database dei fitofarmaci dagli Open Data del Ministero della Salute, senza abbonamenti a database terzi.' : 'Directly downloads registry lists from official Ministry open data, saving you from expensive database subscriptions.' }}
          </p>
        </Card>
        <!-- Card 4 -->
        <Card class="bg-white/5 border-white/10 p-6 text-white">
          <div class="bg-[#16A34A]/20 w-11 h-11 flex items-center justify-center rounded-lg mb-4">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="#86EFAC" stroke-width="2" fill="none"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0zM12 9v4M12 17h.01"/></svg>
          </div>
          <h3 class="text-lg font-semibold mb-2 text-white">{{ currentLang === 'it' ? 'Controlli e Alert di Legge' : 'Legal Safety Alerts' }}</h3>
          <p class="text-sm text-[#DCFCE7]/75 leading-relaxed">
            {{ currentLang === 'it' ? 'Avvisi automatici se il patentino dell\'operatore è scaduto, se un prodotto è stato revocato/bannato o se si tenta di raccogliere prima del tempo di carenza.' : 'Real-time warning alerts for expired application licenses, banned pesticide formulations, and safety intervals.' }}
          </p>
        </Card>
        <!-- Card 5 -->
        <Card class="bg-white/5 border-white/10 p-6 text-white">
          <div class="bg-[#16A34A]/20 w-11 h-11 flex items-center justify-center rounded-lg mb-4">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="#86EFAC" stroke-width="2" fill="none"><path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="8.5" cy="7" r="4"/><polyline points="17 11 19 13 23 9"/></svg>
          </div>
          <h3 class="text-lg font-semibold mb-2 text-white">{{ currentLang === 'it' ? 'Approvazione & Sicurezza' : 'Approval & Security' }}</h3>
          <p class="text-sm text-[#DCFCE7]/75 leading-relaxed">
            {{ currentLang === 'it' ? 'L\'autoregistrazione è disattivata di default. Se abilitata, richiede l\'approvazione esplicita dell\'amministratore e l\'assegnazione alle specifiche aziende.' : 'Self-registration is disabled by default. When enabled, new users require explicit admin approval and manual assignment to specific farms.' }}
          </p>
        </Card>
        <!-- Card 6 -->
        <Card class="bg-white/5 border-white/10 p-6 text-white">
          <div class="bg-[#16A34A]/20 w-11 h-11 flex items-center justify-center rounded-lg mb-4">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="#86EFAC" stroke-width="2" fill="none"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
          </div>
          <h3 class="text-lg font-semibold mb-2 text-white">{{ currentLang === 'it' ? 'Accesso Sicuro Forzato' : 'Forced Secure Login' }}</h3>
          <p class="text-sm text-[#DCFCE7]/75 leading-relaxed">
            {{ currentLang === 'it' ? 'Al primo avvio, l\'utenza admin predefinita richiede obbligatoriamente la configurazione di una password personalizzata per garantire la sicurezza del sistema.' : 'At first boot, the default admin account requires a mandatory password change on login to ensure immediate system security.' }}
          </p>
        </Card>
      </div>
    </section>

    <!-- Project Site & Resources Section -->
    <section class="max-w-[800px] mx-auto my-14 px-5">
      <h2 class="text-center text-3xl font-bold mb-3 text-white">
        {{ currentLang === 'it' ? 'Risorse e Supporto del Progetto' : 'Project Resources & Support' }}
      </h2>
      <p class="text-center text-[#DCFCE7]/75 mb-7">
        {{ currentLang === 'it' 
          ? 'Visita il sito ufficiale del progetto per scaricare documentazione, manuali e guide di installazione.' 
          : 'Visit the official project website to download documentation, manuals, and installation guides.' 
        }}
      </p>
      
      <Card class="bg-white/5 border-2 border-[#16A34A] p-10 max-w-[550px] mx-auto text-center text-white">
        <Badge class="mb-4 bg-[#16A34A] text-white uppercase">
          {{ currentLang === 'it' ? 'Sito Web AgriReg' : 'AgriReg Website' }}
        </Badge>
        <h3 class="text-2xl font-semibold mb-3 text-white">www.agrireg.com</h3>
        <p class="text-sm text-[#DCFCE7]/75 mb-6 leading-relaxed">
          {{ currentLang === 'it' 
            ? 'Sul sito web del progetto troverai tutte le risorse necessarie per configurare ed utilizzare l\'applicazione:' 
            : 'On the project website you will find all the resources required to configure and run the application:' 
          }}
        </p>
        
        <ul class="text-left max-w-[380px] mx-auto mb-7 list-none flex flex-col gap-3 text-sm text-[#DCFCE7]/90">
          <li class="flex gap-2.5 items-start">
            <span class="text-base">🌐</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'Informazioni su AgriReg' : 'Information about AgriReg' }}</strong>: 
              {{ currentLang === 'it' ? 'Ulteriori dettagli sul quaderno di campagna digitale conformità UE.' : 'Further details on the EU compliant digital farm register.' }}
            </span>
          </li>
          <li class="flex gap-2.5 items-start">
            <span class="text-base">🚀</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'Opzioni di Installazione' : 'Installation Options' }}</strong>: 
              {{ currentLang === 'it' ? 'Guida passo-passo per deploy locale, server aziendale, Docker o Cloud.' : 'Step-by-step guides for local, on-premise, Docker or Cloud deployments.' }}
            </span>
          </li>
          <li class="flex gap-2.5 items-start">
            <span class="text-base">📖</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'Manuali Utente' : 'User Manuals' }}</strong>: 
              {{ currentLang === 'it' ? 'Istruzioni complete per l\'uso operativo del registro e degli adempimenti legali.' : 'Full documentation for operating the register and ensuring legal compliance.' }}
            </span>
          </li>
          <li class="flex gap-2.5 items-start">
            <span class="text-base">💡</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'FAQ ed Altre Risorse' : 'FAQs & Resources' }}</strong>: 
              {{ currentLang === 'it' ? 'Risoluzione dei problemi comuni, aggiornamenti fitofarmaci open-data e materiali di supporto.' : 'Common troubleshooting, open-data pesticide updates, and support assets.' }}
            </span>
          </li>
        </ul>
        
        <Button as="a" href="http://www.agrireg.com" target="_blank" variant="accent" size="lg" class="w-full no-underline">
          {{ currentLang === 'it' ? 'Visita il Sito Web' : 'Visit the Website' }}
        </Button>
      </Card>
    </section>

    <!-- FAQ Section -->
    <section style="max-width: 800px; margin: 40px auto 0; padding: 0 20px;">
      <h2 style="text-align: center; font-size: 28px; margin-bottom: 30px; color: white;">FAQ</h2>
      <div style="display: flex; flex-direction: column; gap: 16px;">
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Quali sono le opzioni di installazione disponibili?' : 'What installation options are available?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' 
              ? 'AgriReg può essere eseguito localmente sul computer aziendale o distribuito su server locali e cloud privati utilizzando Docker. Le guide dettagliate per ciascuna opzione di installazione sono disponibili all\'indirizzo www.agrireg.com.' 
              : 'AgriReg can run locally on an office computer or be deployed to local servers and private clouds using Docker. Detailed deployment guides for each installation option are available at www.agrireg.com.' 
            }}
          </p>
        </div>
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Posso usare AgriReg completamente offline?' : 'Can AgriReg run completely offline?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' 
              ? 'Sì, l\'applicazione è offline-first per l\'inserimento dei trattamenti sul campo. È richiesta una connessione di rete solo per gli aggiornamenti anagrafici dal Ministero della Salute e per la configurazione iniziale.' 
              : 'Yes, logging treatments in the field works 100% offline. A network connection is only needed during initial setup and to download database updates from the Ministry.' 
            }}
          </p>
        </div>
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Dove posso trovare i manuali utenti?' : 'Where can I find user manuals?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' 
              ? 'I manuali d\'uso completi, le guide operative e altre risorse di supporto per la conformità legale sono disponibili gratuitamente sul sito web del progetto www.agrireg.com.' 
              : 'Complete user manuals, operating guides, and other support resources for legal compliance are hosted for free on the project website at www.agrireg.com.' 
            }}
          </p>
        </div>
      </div>
    </section>

    <footer style="max-width: 1100px; margin: 48px auto 0; padding: 24px 20px 0; border-top: 1px solid rgba(255,255,255,0.1); display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 16px;">
      <span style="font-size: 13px; color: rgba(236, 253, 245, 0.7);">
        🌿 AgriReg — {{ currentLang === 'it' ? 'Registro Agricolo Digitale' : 'Digital Farm Register' }}
      </span>
      <a
        href="https://buymeacoffee.com/lhackyup"
        target="_blank"
        rel="noopener noreferrer"
        style="display: inline-flex; align-items: center; gap: 8px; padding: 8px 16px; border-radius: 99px; background: #FFDD00; color: #0F172A; font-weight: 700; font-size: 13px; text-decoration: none; box-shadow: 0 2px 8px rgba(0,0,0,0.2);"
      >
        ☕ {{ currentLang === 'it' ? 'Offrimi un caffè' : 'Buy me a coffee' }}
      </a>
    </footer>
  </div>
  <div v-else class="auth-wrapper flex items-center justify-center min-h-screen p-5">
    <Card class="w-full max-w-[420px] p-8 rounded-[16px] border-white/15 bg-[#133A22] text-white shadow-2xl">
      
      <!-- Back to Landing Page & Language Selector -->
      <div class="flex justify-between items-center mb-6 pb-3 border-b border-white/15">
        <a href="#" @click.prevent="showLandingPage = true" class="text-white/70 hover:text-white text-[13px] no-underline flex items-center gap-1.5">
          <svg viewBox="0 0 24 24" width="14" height="14" stroke="currentColor" stroke-width="2" fill="none"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
          {{ currentLang === 'it' ? 'Torna al sito' : 'Back to site' }}
        </a>
        <div class="flex gap-2 items-center">
          <button @click="changeLanguage('it')" :class="currentLang === 'it' ? 'text-[#86EFAC] font-bold' : 'text-white/70'" class="bg-transparent border-0 text-sm cursor-pointer">
            🇮🇹 IT
          </button>
          <span class="text-white/30">|</span>
          <button @click="changeLanguage('en')" :class="currentLang === 'en' ? 'text-[#86EFAC] font-bold' : 'text-white/70'" class="bg-transparent border-0 text-sm cursor-pointer">
            🇬🇧 EN
          </button>
        </div>
      </div>

      <div class="text-center mb-7">
        <svg viewBox="0 0 40 40" width="60" height="60" class="mx-auto mb-3" style="color: var(--secondary); fill: none;">
          <circle cx="20" cy="15" r="8" fill="#DCFCE7" opacity="0.25" />
          <path d="M 28,12 C 28,12 34,10 32,4 C 32,4 26,6 28,12 Z" fill="#86EFAC" />
          <path d="M 8,24 L 20,24 L 20,16 L 32,16 L 32,24 L 34,24" stroke="white" stroke-width="2" stroke-linecap="round" />
          <path d="M 20,16 L 24,8 L 30,8 L 32,16" stroke="white" stroke-width="2" stroke-linecap="round" />
          <circle cx="28" cy="28" r="7" stroke="white" stroke-width="2" fill="#14532D" />
          <circle cx="28" cy="28" r="2" fill="white" />
          <circle cx="12" cy="29" r="4" stroke="white" stroke-width="2" fill="#14532D" />
          <circle cx="12" cy="29" r="1.5" fill="white" />
          <line x1="14" y1="24" x2="14" y2="14" stroke="white" stroke-width="2" />
        </svg>
        <h1 class="text-[28px] font-bold m-0 text-white">AgriReg</h1>
        <p class="text-[13px] text-[#DCFCE7]/75 mt-1">Digital Agricultural Compliance Register</p>
      </div>

      <div v-if="authSuccess" class="bg-[#16A34A]/20 text-[#DCFCE7] border border-[#16A34A]/40 p-3 rounded-lg text-sm mb-5 leading-snug">
        {{ authSuccess }}
      </div>

      <div v-if="authError" class="bg-red-500/20 text-red-200 border border-red-400/40 p-3 rounded-lg text-sm mb-5 leading-snug">
        {{ authError }}
      </div>

      <!-- Login Form -->
      <form v-if="!showRegisterForm" @submit.prevent="login" class="flex flex-col gap-4">
        <div>
          <label class="block mb-1.5 text-[13px] font-medium text-white/85">{{ currentLang === 'it' ? 'Email o Username' : 'Email or Username' }} *</label>
          <Input type="text" v-model="loginEmail" placeholder="email@esempio.com" required class="bg-black/25 border-white/20 text-white placeholder:text-white/40" />
        </div>
        <div>
          <label class="block mb-1.5 text-[13px] font-medium text-white/85">{{ t('passwordLabel') }} *</label>
          <Input type="password" v-model="loginPassword" placeholder="••••••••" required class="bg-black/25 border-white/20 text-white placeholder:text-white/40" />
        </div>
        <Button type="submit" variant="accent" size="lg" class="mt-2 w-full">{{ t('btnLogin') }}</Button>

        <div class="flex items-center gap-2.5 my-1">
          <div class="flex-1 h-px bg-white/20"></div>
          <span class="text-[11px] text-white/60 uppercase">{{ currentLang === 'it' ? 'oppure' : 'or' }}</span>
          <div class="flex-1 h-px bg-white/20"></div>
        </div>

        <Button type="button" variant="outline" class="w-full bg-white/10 border-white/25 text-white hover:bg-white/20 hover:text-white" @click="loginAsDemo">
          👁️ {{ t('btnDemoLogin') }}
        </Button>
        <p v-if="selfRegistrationEnabled" class="text-[13px] text-center text-white/65 mt-3">
          {{ t('noAccountText') }}
          <a href="#" @click.prevent="showRegisterForm = true; authError = ''; authSuccess = ''" class="text-[#86EFAC] font-semibold underline">{{ t('btnGoToRegister') }}</a>
        </p>
      </form>

      <!-- Register Form -->
      <form v-else @submit.prevent="register" class="flex flex-col gap-4">
        <div>
          <label class="block mb-1.5 text-[13px] font-medium text-white/85">Email *</label>
          <Input type="email" v-model="registerEmail" autocomplete="email" placeholder="email@esempio.com" required class="bg-black/25 border-white/20 text-white placeholder:text-white/40" />
        </div>
        <div>
          <label class="block mb-1.5 text-[13px] font-medium text-white/85">{{ t('phoneLabel') }} *</label>
          <Input type="tel" v-model="registerPhone" autocomplete="tel" placeholder="+39 333 1234567" required class="bg-black/25 border-white/20 text-white placeholder:text-white/40" />
        </div>
        <div>
          <label class="block mb-1.5 text-[13px] font-medium text-white/85">{{ t('passwordLabel') }} *</label>
          <Input type="password" v-model="registerPassword" autocomplete="new-password" placeholder="••••••••" required class="bg-black/25 border-white/20 text-white placeholder:text-white/40" />
        </div>
        <div>
          <label class="block mb-1.5 text-[13px] font-medium text-white/85">{{ t('roleLabel') }} *</label>
          <select v-model="registerRole" class="w-full h-10 px-3 rounded-[10px] border border-white/20 bg-black/25 text-white text-sm">
            <option value="owner" class="text-black">{{ t('roleOwner') }}</option>
            <option value="operator" class="text-black">{{ t('roleOperator') }}</option>
            <option value="read_only" class="text-black">{{ t('roleReadOnly') }}</option>
          </select>
        </div>
        <Button type="submit" variant="accent" size="lg" class="mt-2 w-full">{{ t('btnRegister') }}</Button>
        <p class="text-[13px] text-center text-white/65 mt-3">
          {{ t('haveAccountText') }}
          <a href="#" @click.prevent="showRegisterForm = false; authError = ''; authSuccess = ''" class="text-[#86EFAC] font-semibold underline">{{ t('btnGoToLogin') }}</a>
        </p>
      </form>
    </Card>
  </div>
</template>
