PetiteVue.createApp({
    //$delimiters: ['${', '}'],  // https://github.com/vuejs/petite-vue/pull/100
    activeTab: defaultTab,
    selectedTimezone: userTimeZone,
    vibrantColorsEnabled: JSON.parse(
        localStorage.getItem("wakapi_vibrant_colors"),
    ) || false,
    labels: {},
    get tzOptions() {
        return [
            defaultTzOption,
            ...tzs.sort().map((tz) => ({ value: tz, text: tz })),
        ];
    },
    updateTab() {
        this.activeTab = window.location.hash.slice(1) || defaultTab;
    },
    isActive(tab) {
        return this.activeTab === tab;
    },
    confirmChangeUsername() {
        if (confirm("确定吗？此操作无法撤销。")) {
            document.querySelector("#form-change-username").submit();
        }
    },
    confirmRegenerate() {
        if (confirm("确定吗？")) {
            document.querySelector("#form-regenerate-summaries").submit();
        }
    },
    confirmWakatimeImport() {
        if (confirm("确定吗？导入操作无法撤销。")) {
            // weird hack to sync the "legacy importer" form field from the wakatime connection form to the (invisible) import form
            // the checkbox only exists in the legacy (api key) connection form, i.e. not for oauth-connected users
            const legacyImporterCheckbox = document.getElementById("use_legacy_importer_tmp")
            document.getElementById("use_legacy_importer").value = (legacyImporterCheckbox?.checked || false).toString()
            document.querySelector("#form-import-wakatime").submit();
        }
    },
    confirmClearData() {
        if (confirm("确定吗？此操作无法撤销！")) {
            document.querySelector("#form-clear-data").submit();
        }
    },
    confirmDeleteAccount() {
        if (confirm("确定吗？此操作无法撤销！")) {
            document.querySelector("#form-delete-user").submit();
        }
    },
    onToggleVibrantColors() {
        localStorage.setItem("wakapi_vibrant_colors", this.vibrantColorsEnabled);
    },
    showProjectAddButton(index) {
        this.labels[index] = true;
    },
    async webAuthnAdd() {
        const options = await fetch("settings/webauthn/options/").then(res => res.json());
        console.log("Starting WebAuthn registration with options:", options);
        SimpleWebAuthnBrowser.startRegistration({ optionsJSON: options.publicKey })
            .then((credential) => {
                console.log("WebAuthn registration successful:", credential);
                document.getElementById(
                    "credential_json",
                ).value = JSON.stringify(credential);
                document.getElementById("form-webauthn-add").submit();
            })
            .catch((error) => {
                console.error(error);
                alert(`错误：${error.message}`);
            });
    },
    mounted() {
        this.updateTab();
        window.addEventListener("hashchange", () => this.updateTab());
    },
}).mount("#settings-page");
