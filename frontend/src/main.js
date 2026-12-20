import SettingsIcon from '~icons/mdi/cog';
import HistoryIcon from '~icons/mdi/history';
import OpenFileIcon from '~icons/mdi/folder-open';
import QuitIcon from '~icons/mdi/exit-to-app';
import EarthIcon from '~icons/mdi/earth';
import LockIcon from '~icons/mdi/lock';
import LockOffIcon from '~icons/mdi/lock-off';
import TabIcon from './assets/tabicon.svg?raw';

import {PlayStream, CloseStream, OpenFile, SetAlwaysOnTop, Quit} from '../bindings/github.com/jaesung9507/playgo/playerservice.js';
import {Events, System} from '@wailsio/runtime';

if (System.IsMac()) {
    document.documentElement.classList.add("platform-mac");
    Events.On("common:WindowFullscreen", () => {
        document.documentElement.classList.toggle("window-fullscreen", true);
    });
    Events.On("common:WindowUnFullscreen", () => {
        document.documentElement.classList.toggle("window-fullscreen", false);
    });
}

let autoReconnectEnabled = false;
let alwaysOnTop = false;
let tabs = [];
let activeTab = 0;
let nextTabID = 0;
let historyEntries = [];

const storageKeyURL = "playgo:ui:url";
const storageKeyAutoReconnect = "playgo:setting:autoReconnect";
const storageKeyAlwaysOnTop = "playgo:setting:alwaysOnTop";
const storageKeyHistory = "playgo:history";
const maxHistoryEntries = 100;

const pagePrefix = "playgo://";

const tabStrip = document.getElementById("tabStrip");
const btnNewTab = document.getElementById("btnNewTab");
const btnPlayGo = document.getElementById("btnPlayGo");
const btnReconnect = document.getElementById("btnReconnect");
const inputURL = document.getElementById("inputURL");
const iconURL = document.getElementById("iconURL");
const elVideos = document.getElementById("elVideos");
const btnMenu = document.getElementById("btnMenu");
const dropdownMenu = document.getElementById("dropdownMenu");
const menuOpenFile = document.getElementById("menuOpenFile");
const menuHistory = document.getElementById("menuHistory");
const historySubmenu = document.getElementById("historySubmenu");
const historyMenuList = document.getElementById("historyMenuList");
const menuAllHistory = document.getElementById("menuAllHistory");
const menuSettings = document.getElementById("menuSettings");
const menuQuit = document.getElementById("menuQuit");

for (const [element, svg] of [
    [menuOpenFile, OpenFileIcon],
    [menuHistory, HistoryIcon],
    [menuAllHistory, HistoryIcon],
    [menuSettings, SettingsIcon],
    [menuQuit, QuitIcon],
]) {
    const icon = document.createElement("span");
    icon.className = "menu-icon";
    icon.innerHTML = svg;
    element.prepend(icon);
}

const panels = Object.fromEntries(
    Object.entries(import.meta.glob('./panels/*.html', {query: '?raw', import: 'default', eager: true}))
        .map(([path, html]) => [path.replace('./panels/', '').replace('.html', ''), html])
);

const settings = {
    autoReconnect: {
        get: () => autoReconnectEnabled,
        set: (on) => {
            autoReconnectEnabled = on;
            localStorage.setItem(storageKeyAutoReconnect, on);
            if (!on) {
                tabs.forEach(clearAutoReconnect);
            }
        },
    },
    alwaysOnTop: {
        get: () => alwaysOnTop,
        set: (on) => {
            alwaysOnTop = on;
            localStorage.setItem(storageKeyAlwaysOnTop, on);
            SetAlwaysOnTop(on);
        },
    },
};

function setURLIcon(svg, title = "", color = "") {
    iconURL.innerHTML = svg;
    iconURL.title = title;
    iconURL.style.color = color;
}

function initialize() {
    historyEntries = loadHistory();
    tabs = [createTab()];
    tabs[0].draft = localStorage.getItem(storageKeyURL) || "";
    inputURL.value = tabs[0].draft;

    autoReconnectEnabled = localStorage.getItem(storageKeyAutoReconnect) === "true";

    alwaysOnTop = localStorage.getItem(storageKeyAlwaysOnTop) === "true";
    if (alwaysOnTop) {
        SetAlwaysOnTop(true);
    }

    renderTabs();
    syncControls();
    applySecure(tabs[activeTab]);
    refreshHistoryViews();
}

function createPageView(name) {
    const view = document.createElement("div");
    view.className = "page-view";

    const body = document.createElement("div");
    body.className = "page-body";
    body.innerHTML = panels[name] || "";
    view.append(body);

    view.addEventListener("change", (event) => {
        const key = event.target.dataset.setting;
        if (key) {
            settings[key].set(event.target.checked);
            syncSettings();
        }
    });

    for (const input of view.querySelectorAll("[data-setting]")) {
        input.checked = settings[input.dataset.setting].get();
    }

    if (name === "history") {
        setupHistoryPage(view);
    }

    return view;
}

function syncSettings() {
    for (const tab of tabs) {
        for (const input of tab.pageView?.querySelectorAll("[data-setting]") || []) {
            input.checked = settings[input.dataset.setting].get();
        }
    }
}

function loadHistory() {
    try {
        const stored = JSON.parse(localStorage.getItem(storageKeyHistory) || "[]");
        if (!Array.isArray(stored)) {
            return [];
        }

        return stored
            .filter(entry => entry && typeof entry.url === "string" && entry.url)
            .map(entry => ({
                url: entry.url,
                title: typeof entry.title === "string" ? entry.title : "",
                icon: typeof entry.icon === "string" ? entry.icon : "",
                visitedAt: Number(entry.visitedAt) || 0,
            }))
            .slice(0, maxHistoryEntries);
    } catch (e) {
        console.error("failed to load history:", e);
        return [];
    }
}

function saveHistory() {
    localStorage.setItem(storageKeyHistory, JSON.stringify(historyEntries));
}

function historyTitle(entry) {
    if (entry.title) {
        return entry.title;
    }

    if (entry.url.startsWith("file://")) {
        const name = entry.url.slice(entry.url.lastIndexOf("/") + 1);
        if (name) {
            try {
                return decodeURIComponent(name);
            } catch {
                return name;
            }
        }
    }

    try {
        return new URL(entry.url).hostname || entry.url;
    } catch {
        return entry.url;
    }
}

function formatHistoryTime(timestamp) {
    if (!timestamp) {
        return "";
    }

    try {
        return new Date(timestamp).toLocaleString();
    } catch {
        return "";
    }
}

function recordHistory(url) {
    if (!url || url.startsWith(pagePrefix)) {
        return;
    }

    const previous = historyEntries.find(entry => entry.url === url);
    historyEntries = [
        {
            url,
            title: previous?.title || "",
            icon: previous?.icon || "",
            visitedAt: Date.now(),
        },
        ...historyEntries.filter(entry => entry.url !== url),
    ].slice(0, maxHistoryEntries);

    saveHistory();
    refreshHistoryViews();
}

function updateHistoryInfo(url, info) {
    const entry = historyEntries.find(entry => entry.url === url);
    if (!entry) {
        return;
    }

    let changed = false;
    if (info?.title && entry.title !== info.title) {
        entry.title = info.title;
        changed = true;
    }
    if (typeof info?.icon === "string" && entry.icon !== info.icon) {
        entry.icon = info.icon;
        changed = true;
    }
    if (!changed) {
        return;
    }

    saveHistory();
    refreshHistoryViews();
}

function clearHistory() {
    historyEntries = [];
    saveHistory();
    refreshHistoryViews();
}

function createHistoryIcon(entry, className) {
    const icon = document.createElement("span");
    icon.className = className;
    icon.append(createTabIcon({url: entry.url, info: {icon: entry.icon}}));
    return icon;
}

function createHistoryMenuEntry(entry) {
    const link = document.createElement("a");
    link.href = "#";
    link.className = "history-menu-entry";
    link.dataset.historyUrl = entry.url;
    link.title = entry.url;

    const icon = createHistoryIcon(entry, "history-menu-icon");

    const title = document.createElement("span");
    title.className = "history-menu-title";
    title.textContent = historyTitle(entry);

    link.append(icon, title);
    return link;
}

function renderHistoryMenu() {
    historyMenuList.replaceChildren();

    if (historyEntries.length === 0) {
        const empty = document.createElement("div");
        empty.className = "history-menu-empty";
        empty.textContent = "No history yet";
        historyMenuList.append(empty);
        return;
    }

    for (const entry of historyEntries.slice(0, 8)) {
        historyMenuList.append(createHistoryMenuEntry(entry));
    }

    syncHistoryMenu();
}

function syncHistoryMenu() {
    const disabled = tabs[activeTab]?.isPlaying === true;
    for (const link of historyMenuList.querySelectorAll("[data-history-url]")) {
        link.classList.toggle("disabled", disabled);
        link.setAttribute("aria-disabled", String(disabled));
    }
}

function renderHistoryPage(view) {
    const list = view.querySelector(".history-list");
    if (!list) {
        return;
    }

    const count = view.querySelector(".history-count");
    if (count) {
        count.textContent = `${historyEntries.length} ${historyEntries.length === 1 ? "entry" : "entries"}`;
    }

    const clear = view.querySelector(".clear-history-button");
    if (clear) {
        clear.disabled = historyEntries.length === 0;
    }

    list.replaceChildren();
    if (historyEntries.length === 0) {
        const empty = document.createElement("li");
        empty.className = "history-empty";
        empty.textContent = "No history yet";
        list.append(empty);
        return;
    }

    for (const entry of historyEntries) {
        const item = document.createElement("li");
        item.className = "history-item";

        const link = document.createElement("button");
        link.type = "button";
        link.className = "history-link";
        link.dataset.historyUrl = entry.url;
        link.title = entry.url;

        const icon = createHistoryIcon(entry, "history-icon");

        const details = document.createElement("span");
        details.className = "history-details";

        const title = document.createElement("span");
        title.className = "history-title";
        title.textContent = historyTitle(entry);

        const url = document.createElement("span");
        url.className = "history-url";
        url.textContent = entry.url;

        const time = document.createElement("span");
        time.className = "history-time";
        time.textContent = formatHistoryTime(entry.visitedAt);

        details.append(title, url, time);
        link.append(icon, details);
        item.append(link);
        list.append(item);
    }
}

function setupHistoryPage(view) {
    view.addEventListener("click", (event) => {
        if (event.target.closest(".clear-history-button")) {
            clearHistory();
            return;
        }

        const link = event.target.closest("[data-history-url]");
        if (link) {
            event.preventDefault();
            openHistoryURL(link.dataset.historyUrl);
        }
    });

    renderHistoryPage(view);
}

function refreshHistoryViews() {
    renderHistoryMenu();

    for (const tab of tabs) {
        if (tab.url === `${pagePrefix}history` && tab.pageView) {
            renderHistoryPage(tab.pageView);
        }
    }
}

function openHistoryURL(url) {
    if (!url) {
        return;
    }

    closeMenu();
    const tab = tabs[activeTab];
    if (tab.isPlaying) {
        return;
    }

    clearAutoReconnect(tab);
    inputURL.value = url;
    recordHistory(url);
    playTab(tab, url);
}

function closeHistorySubmenu() {
    historySubmenu.classList.remove("show");
    menuHistory.classList.remove("active");
    menuHistory.setAttribute("aria-expanded", "false");
}

function closeMenu() {
    dropdownMenu.classList.remove("show");
    btnMenu.classList.remove("active");
    closeHistorySubmenu();
}

function createTab(url = "") {
    const tab = {
        id: String(nextTabID++),
        url: "",
        draft: url,
        info: null,
        pageName: "",
        view: document.createElement("div"),
        video: document.createElement("video"),
        poster: document.createElement("img"),
        pageView: null,
        mediaSource: null,
        sourceBuffer: null,
        frameQueue: [],
        isAppending: false,
        isPlaying: false,
        isConnecting: false,
        isReconnecting: false,
        isUserStopping: false,
        autoReconnectCnt: 0,
        autoReconnectTimeout: null,
        secure: null,
    };

    tab.view.className = "tab-view";
    tab.view.hidden = true;
    tab.video.controls = true;
    tab.poster.src = "/poster.png";

    tab.video.addEventListener("playing", () => {
        tab.poster.style.display = "none";
    });

    tab.video.addEventListener("error", () => {
        const error = tab.video.error;
        if (!error) {
            return;
        }

        console.error(`video error: code=${error.code}, message=${error.message}`);
        showError(tab, error.message);
        stopTab(tab);
    });

    tab.view.append(tab.video, tab.poster);
    elVideos.append(tab.view);
    setTabURL(tab, url);

    return tab;
}

function showError(tab, message) {
    tab.pageName = "error";
    tab.pageView = createPageView("error");
    tab.pageView.querySelector(".page-message").textContent = message;
    tab.view.replaceChildren(tab.pageView);
}

function setTabURL(tab, url) {
    tab.url = url;

    if (!url.startsWith(pagePrefix)) {
        if (tab.view.firstChild !== tab.video) {
            tab.view.replaceChildren(tab.video, tab.poster);
        }
        return;
    }

    const name = url.slice(pagePrefix.length);
    if (!panels[name] || name === "error") {
        showError(tab, `Unknown page: ${url}`);
        return;
    }

    if (tab.pageName !== name) {
        tab.pageView = createPageView(name);
        tab.pageName = name;
    }
    tab.view.replaceChildren(tab.pageView);
}

function findTab(id) {
    return tabs.find(tab => tab.id === id) || null;
}

function tabTitle(tab) {
    if (tab.info?.title) {
        return tab.info.title;
    }

    if (!tab.url) {
        return "New Tab";
    }

    if (tab.url.startsWith(pagePrefix)) {
        const name = tab.url.slice(pagePrefix.length);
        if (!name) {
            return "Error";
        }
        return name[0].toUpperCase() + name.slice(1);
    }

    if (tab.url.startsWith("file://")) {
        const name = tab.url.slice(tab.url.lastIndexOf("/") + 1);
        if (!name) {
            return tab.url;
        }
        try {
            return decodeURIComponent(name);
        } catch {
            return name;
        }
    }

    try {
        return new URL(tab.url).hostname || tab.url;
    } catch {
        return tab.url;
    }
}

function createIcon(svg) {
    const el = document.createElement("span");
    el.className = "tab-icon";
    el.innerHTML = svg;
    return el;
}

function createTabIcon(tab) {
    if (!tab.url) {
        return createIcon(TabIcon);
    }

    if (tab.url.startsWith(pagePrefix)) {
        if (tab.url === `${pagePrefix}settings`) {
            return createIcon(SettingsIcon);
        }
        if (tab.url === `${pagePrefix}history`) {
            return createIcon(HistoryIcon);
        }
        return createIcon(EarthIcon);
    }

    let url;
    try {
        if (tab.info?.icon) {
            url = new URL(tab.info.icon)
        } else {
            url = `${new URL(tab.url).origin}/favicon.ico`;
        }
    } catch {
        return createIcon(EarthIcon);
    }

    const img = new Image();
    img.className = "tab-icon";
    img.onerror = () => img.replaceWith(createIcon(EarthIcon));
    img.src = url;
    return img;
}

function renderTabs() {
    tabStrip.replaceChildren();

    tabs.forEach((tab, index) => {
        tab.view.hidden = index !== activeTab;

        const el = document.createElement("div");
        el.className = index === activeTab ? "tab active" : "tab";
        el.dataset.index = index;

        const select = document.createElement("button");
        select.className = "tab-main";
        select.title = tab.info?.title || tab.url;
        select.setAttribute("role", "tab");
        select.setAttribute("aria-selected", index === activeTab);
        select.append(createTabIcon(tab));

        const title = document.createElement("span");
        title.textContent = tabTitle(tab);
        select.append(title);
        el.append(select);

        const close = document.createElement("button");
        close.className = "tab-close";
        close.dataset.close = index;
        close.textContent = "×";
        close.setAttribute("aria-label", "Close tab");
        el.append(close);

        tabStrip.append(el);
    });
}

function syncControls() {
    const tab = tabs[activeTab];
    const onPage = tab.url.startsWith(pagePrefix) && tab.pageName !== "error";

    btnPlayGo.innerText = !tab.isPlaying ? "PlayGo" : tab.isConnecting ? "Cancel" : "Stop";
    inputURL.disabled = tab.isPlaying;
    btnReconnect.disabled = onPage || !tab.isPlaying || tab.isConnecting;
    menuOpenFile.classList.toggle("disabled", tab.isPlaying);
    syncHistoryMenu();
}

function activateTab(index) {
    const hadFocus = tabStrip.contains(document.activeElement);
    tabs[activeTab].draft = inputURL.value;
    activeTab = index;
    inputURL.value = tabs[index].draft || tabs[index].url;
    renderTabs();
    if (hadFocus) {
        tabStrip.querySelector(".tab.active .tab-main").focus();
    }
    syncControls();
    applySecure(tabs[index]);
}

function closeTab(index) {
    const tab = tabs[index];
    CloseStream(tab.id);
    resetVideo(tab);
    tab.view.remove();

    tabs.splice(index, 1);
    if (tabs.length < 1) {
        Quit();
        return;
    }

    if (index === activeTab) {
        activeTab = Math.min(activeTab, tabs.length - 1);
        inputURL.value = tabs[activeTab].draft || tabs[activeTab].url;
        applySecure(tabs[activeTab]);
    } else if (index < activeTab) {
        activeTab--;
    }

    renderTabs();
    syncControls();
}

function newTab() {
    tabs[activeTab].draft = inputURL.value;
    tabs.push(createTab());
    activeTab = tabs.length - 1;
    inputURL.value = "";
    renderTabs();
    syncControls();
    applySecure(tabs[activeTab]);
    inputURL.focus();
}

function openPage(name) {
    const url = pagePrefix + name;
    const index = tabs.findIndex(tab => tab.url === url);
    if (index >= 0) {
        activateTab(index);
        return;
    }

    tabs[activeTab].draft = inputURL.value;
    tabs.push(createTab(url));
    activeTab = tabs.length - 1;
    inputURL.value = url;
    renderTabs();
    syncControls();
    applySecure(tabs[activeTab]);
}

function clearAutoReconnect(tab) {
    if (tab.autoReconnectTimeout !== null) {
        clearTimeout(tab.autoReconnectTimeout);
        tab.autoReconnectTimeout = null;
    }
}

function reconnectTab(tab) {
    if (tab.autoReconnectCnt > 0) {
        tab.autoReconnectTimeout = setTimeout(() => {
            if (autoReconnectEnabled) {
                playTab(tab);
            }
            tab.autoReconnectTimeout = null;
        }, 1000);
    } else {
        playTab(tab);
    }
    tab.autoReconnectCnt++;
}

function playTab(tab, url) {
    url = url || tab.url;
    if (!url || url.startsWith(pagePrefix)) {
        return;
    }

    CloseStream(tab.id);
    tab.id = String(nextTabID++);

    localStorage.setItem(storageKeyURL, url);
    if (url !== tab.url) {
        tab.info = null;
    }
    setTabURL(tab, url);
    tab.isPlaying = true;
    tab.isConnecting = true;
    tab.secure = null;
    renderTabs();
    syncControls();

    PlayStream(tab.id, url).then(ok => {
        if (!ok) {
            tab.isUserStopping = false;
            tab.isPlaying = false;
            tab.isConnecting = false;
            syncControls();
        }
    });
}

function stopTab(tab) {
    tab.isUserStopping = true;
    CloseStream(tab.id);
}

function onPlayGo() {
    const tab = tabs[activeTab];

    if (tab.isPlaying) {
        stopTab(tab);
        return;
    }

    clearAutoReconnect(tab);

    const url = inputURL.value;
    if (!url) {
        return;
    }

    if (url.startsWith(pagePrefix)) {
        tab.info = null;
        tab.secure = null;
        setTabURL(tab, url);
        renderTabs();
        syncControls();
        applySecure(tab);
        return;
    }

    recordHistory(url);
    playTab(tab, url);
}

btnPlayGo.addEventListener("click", onPlayGo);

btnMenu.addEventListener("click", () => {
    const open = !dropdownMenu.classList.contains("show");
    dropdownMenu.classList.toggle("show", open);
    btnMenu.classList.toggle("active", open);
    if (!open) {
        closeHistorySubmenu();
    }
});

menuHistory.addEventListener("click", () => {
    const open = !historySubmenu.classList.contains("show");
    if (open) {
        renderHistoryMenu();
    }
    historySubmenu.classList.toggle("show", open);
    menuHistory.classList.toggle("active", open);
    menuHistory.setAttribute("aria-expanded", String(open));
});

historySubmenu.addEventListener("click", (event) => {
    const link = event.target.closest("[data-history-url]");
    if (!link || link.classList.contains("disabled")) {
        return;
    }

    event.preventDefault();
    openHistoryURL(link.dataset.historyUrl);
});

menuAllHistory.addEventListener("click", (event) => {
    event.preventDefault();
    closeMenu();
    openPage("history");
});

btnReconnect.addEventListener("click", () => {
    const tab = tabs[activeTab];
    tab.isReconnecting = true;
    CloseStream(tab.id);
});

window.addEventListener("click", (event) => {
    if (!event.target.closest(".dropdown") || event.target.closest("a:not(.disabled)")) {
        closeMenu();
    }
});

menuOpenFile.addEventListener("click", () => {
    if (!menuOpenFile.classList.contains("disabled")) {
        OpenFile().then(filePath => {
            if (filePath) {
                inputURL.value = filePath;
                onPlayGo();
            }
        });
    }
});

menuSettings.addEventListener("click", () => openPage("settings"));

menuQuit.addEventListener("click", Quit);

btnNewTab.addEventListener("click", newTab);

tabStrip.addEventListener("click", (event) => {
    const close = event.target.closest("[data-close]");
    if (close) {
        closeTab(Number(close.dataset.close));
        return;
    }

    const tab = event.target.closest(".tab");
    if (tab && Number(tab.dataset.index) !== activeTab) {
        activateTab(Number(tab.dataset.index));
    }
});

inputURL.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
        event.preventDefault();
        onPlayGo();
    }
});

function resetVideo(tab) {
    tab.poster.style.display = "block";
    tab.frameQueue = [];
    tab.isAppending = false;
    tab.mediaSource = null;
    tab.sourceBuffer = null;
    tab.isPlaying = false;
    tab.isConnecting = false;
    tab.secure = null;

    if (tab.video.src) {
        window.URL.revokeObjectURL(tab.video.src);
    }

    tab.video.pause();
    tab.video.removeAttribute("src");
    tab.video.currentTime = 0;
    tab.video.load();

    if (tab === tabs[activeTab]) {
        syncControls();
        applySecure(tab);
    }
}

Events.On("OnInfo", function (event) {
    const [id, info] = event.data;
    const tab = findTab(id);
    if (!tab) {
        return;
    }

    tab.info = info;
    updateHistoryInfo(tab.url, info);
    renderTabs();
});

Events.On("OnError", function (event) {
    const [id, message] = event.data;
    const tab = findTab(id);
    if (tab) {
        showError(tab, message);
    }
});

Events.On("OnSecureInfo", function (event) {
    const [id, secured, trusted, info] = event.data;
    const tab = findTab(id);
    if (!tab) {
        return;
    }

    tab.secure = {secured, trusted, info};
    if (tab === tabs[activeTab]) {
        applySecure(tab);
    }
});

function applySecure(tab) {
    if (tab.url.startsWith(pagePrefix)) {
        setURLIcon(TabIcon);
        return;
    }

    const secure = tab.secure;
    if (!secure) {
        setURLIcon(EarthIcon);
        return;
    }

    if (!secure.secured) {
        setURLIcon(LockOffIcon, "Connection not secure", "firebrick");
        return;
    }

    const details = Object.entries(secure.info).map(([k, v]) => `${k}: ${v}`).join("\n");
    if (secure.trusted) {
        setURLIcon(LockIcon, "Connection secure\n\n" + details);
    } else {
        setURLIcon(LockIcon, "Connection not verified\n\n" + details, "firebrick");
    }
}

Events.On("OnInit", function (event) {
    const [id, meta, init] = event.data;
    const tab = findTab(id);
    if (!tab) {
        return;
    }

    tab.isConnecting = false;
    tab.autoReconnectCnt = 0;
    if (tab === tabs[activeTab]) {
        syncControls();
    }

    const mediaSource = new MediaSource();
    tab.mediaSource = mediaSource;
    tab.video.src = window.URL.createObjectURL(mediaSource);

    mediaSource.addEventListener("sourceopen", () => {
        if (mediaSource.sourceBuffers.length > 0) {
            return;
        }

        try {
            tab.sourceBuffer = mediaSource.addSourceBuffer(`video/mp4; codecs="${meta}"`);
        } catch (e) {
            console.error("failed to add source buffer:", e);
            return;
        }

        const sourceBuffer = tab.sourceBuffer;
        sourceBuffer.mode = "segments";
        sourceBuffer.addEventListener("updateend", () => onUpdateEnd(tab));
        sourceBuffer.addEventListener("error", (e) => console.error("source buffer error:", e));

        const initAppendDone = () => {
            sourceBuffer.removeEventListener("updateend", initAppendDone);
            Events.Emit("OnUpdateEnd", tab.id);
            tab.video.play().catch(e => console.error("failed to play video:", e));
        };
        sourceBuffer.addEventListener("updateend", initAppendDone);
        pushBuffer(tab, init);
    });
});

Events.On("OnStreamStop", (event) => {
    const tab = findTab(event.data);
    if (!tab) {
        return;
    }

    resetVideo(tab);

    if (tab.isUserStopping) {
        tab.isUserStopping = false;
        tab.autoReconnectCnt = 0;
        return;
    }

    if (tab.isReconnecting) {
        tab.isReconnecting = false;
        playTab(tab);
        return;
    }

    if (autoReconnectEnabled) {
        reconnectTab(tab);
    }
});

Events.On("OnFrame", function (event) {
    const [id, data] = event.data;
    const tab = findTab(id);
    if (tab) {
        pushBuffer(tab, data);
    }
});

function pushBuffer(tab, encoded) {
    const decoded = atob(encoded);
    const arr = new Uint8Array(decoded.length);
    for (let i = 0; i < decoded.length; i++) {
        arr[i] = decoded.charCodeAt(i);
    }
    tab.frameQueue.push(arr.buffer);
    appendNextFrame(tab);
}

function appendNextFrame(tab) {
    if (tab.isAppending || tab.frameQueue.length === 0 || !tab.sourceBuffer || tab.sourceBuffer.updating) {
        return;
    }

    tab.isAppending = true;
    const frame = tab.frameQueue.shift();

    appendFrameData(tab, frame);
}

function appendFrameData(tab, frame) {
    try {
        tab.sourceBuffer.appendBuffer(frame);
    } catch (e) {
        console.error("failed to append frame:", e);
        tab.isAppending = false;
    }
}

function trySkipGap(tab) {
    if (tab.video.paused || tab.video.ended || !tab.video.buffered.length) {
        return;
    }

    let target = -1;
    for (let i = 0; i < tab.video.buffered.length; i++) {
        const start = tab.video.buffered.start(i);
        if (tab.video.currentTime >= start && tab.video.currentTime < tab.video.buffered.end(i)) {
            return;
        }
        if (start > tab.video.currentTime) {
            target = start;
            break;
        }
    }

    const gap = target - tab.video.currentTime;
    if (gap <= 0 || gap > 2.0) {
        return;
    }

    tab.video.currentTime = target + 0.001;
}

function onUpdateEnd(tab) {
    tab.isAppending = false;
    if (tab.video.paused) {
        tab.video.play().catch(e => console.warn("failed to resume play:", e));
    }
    appendNextFrame(tab);
    trySkipGap(tab);
}

initialize();
