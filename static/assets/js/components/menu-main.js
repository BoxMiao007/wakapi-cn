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
        } catch (e) {
            // not logged in or unreachable - just don't show the switcher
        }
    },
    switchSpace(id) {
        document.cookie = 'wakapi_subuser=' + encodeURIComponent(id) + '; path=/; max-age=31536000; SameSite=Lax'
        window.location.href = 'summary'
    }
}).mount('#main-menu')
