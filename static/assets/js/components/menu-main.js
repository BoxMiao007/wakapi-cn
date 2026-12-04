PetiteVue.createApp({
    $delimiters: ['${', '}'],
    state: {
        showDropdownResources: false,
        showDropdownSpaces: false,
        showDropdownUser: false,
        showApiKey: false
    },
    subUsers: [],
    activeSpace: '',
    mounted() {
        window.addEventListener('click', (e) => {
            const skip = findParentAttribute(e.target, 'data-trigger-for')?.value
            Object.keys(this.state).filter(k => k !== skip).forEach(k => this.state[k] = false)
        })
        this.loadSubUsers()
    },
    async loadSubUsers() {
        try {
            const res = await fetch('api/subusers', { headers: { 'Accept': 'application/json' } })
            if (!res.ok) return
            const data = await res.json()
            this.subUsers = data.users || []
            this.activeSpace = data.active || ''
            this.renderSpaceItems()
        } catch (e) {
            // not logged in or unreachable - just don't show the switcher
        }
    },
    // Build the dropdown entries imperatively so we don't depend on template
    // interpolation syntax (the bundled petite-vue build does not reliably
    // expand custom delimiters inside v-for blocks).
    renderSpaceItems() {
        const container = document.getElementById('space-menu-items')
        if (!container) return
        container.innerHTML = ''
        ;(this.subUsers || []).forEach((u) => {
            const row = document.createElement('div')
            row.className = 'submenu-item'

            const link = document.createElement('a')
            link.className = 'flex justify-between w-full text-foreground items-center px-2 font-semibold cursor-pointer'
            link.addEventListener('click', () => this.switchSpace(u.id))

            const name = document.createElement('span')
            name.className = 'text-sm'
            name.textContent = u.name

            const check = document.createElement('span')
            check.className = 'inline text-foreground'
            check.textContent = u.id === this.activeSpace ? '✓' : ''

            link.appendChild(name)
            link.appendChild(check)
            row.appendChild(link)
            container.appendChild(row)
        })
    },
    switchSpace(id) {
        document.cookie = 'wakapi_subuser=' + encodeURIComponent(id) + '; path=/; max-age=31536000; SameSite=Lax'
        window.location.href = 'summary'
    }
}).mount('#main-menu')
