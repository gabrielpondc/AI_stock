// web-bridge.js
if (!window.go) {
    console.log('Running in web mode, initializing bridge...');

    window.go = {
        main: {
            App: new Proxy({}, {
                get(target, prop) {
                    return async (...args) => {
                        const response = await fetch('/api/call', {
                            method: 'POST',
                            headers: {
                                'Content-Type': 'application/json',
                            },
                            body: JSON.stringify({
                                method: prop,
                                args: args,
                            }),
                        });
                        if (!response.ok) {
                            const text = await response.text();
                            if (text) {
                                const error = JSON.parse(text);
                                throw new Error(error.error || 'API call failed');
                            }
                            throw new Error('API call failed');
                        }
                        const responseText = await response.text();
                        if (!responseText) {
                            return null;
                        }
                        return JSON.parse(responseText);
                    };
                }
            })
        }
    };

    const eventListeners = {};
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const ws = new WebSocket(`${protocol}//${window.location.host}/ws`);

    ws.onmessage = (event) => {
        try {
            const msg = JSON.parse(event.data);
            const listeners = eventListeners[msg.event];
            if (listeners) {
                listeners.forEach(callback => {
                    try {
                        if (Array.isArray(msg.data)) {
                            const iterator = msg.data[Symbol.iterator];
                            if (typeof iterator === 'function') {
                                callback(...msg.data);
                            } else {
                                callback(msg.data);
                            }
                        } else {
                            callback(msg.data);
                        }
                    } catch (err) {
                        console.error('Error in event listener callback:', err, msg.data);
                        // Fallback: try calling with the data as a single argument if spread failed
                        try {
                            callback(msg.data);
                        } catch (e) {
                            console.error('Fallback callback failed:', e);
                        }
                    }
                });
            }
        } catch (e) {
            console.error('Failed to process WS message:', e);
        }
    };

    ws.onclose = () => {
        console.log('WS connection closed, retrying in 3s...');
        setTimeout(() => {
            window.location.reload();
        }, 3000);
    };

    window.runtime = {
        EventsOnMultiple(eventName, callback, maxCallbacks) {
            if (!eventListeners[eventName]) {
                eventListeners[eventName] = [];
            }
            eventListeners[eventName].push(callback);
        },
        EventsOn(eventName, callback) {
            this.EventsOnMultiple(eventName, callback, -1);
        },
        EventsOff(eventName) {
            delete eventListeners[eventName];
        },
        EventsOffAll() {
            Object.keys(eventListeners).forEach(key => delete eventListeners[key]);
        },
        EventsEmit(eventName, ...args) {
            if (ws.readyState === WebSocket.OPEN) {
                ws.send(JSON.stringify({ event: eventName, data: args }));
            } else {
                console.warn('WebSocket not open, cannot emit event:', eventName);
            }
        },
        WindowReload() {
            window.location.reload();
        },
        WindowReloadApp() {
            window.location.reload();
        },
        LogInfo(msg) { console.log(msg); },
        LogDebug(msg) { console.debug(msg); },
        LogWarning(msg) { console.warn(msg); },
        LogError(msg) { console.error(msg); },
        LogFatal(msg) { console.error('FATAL:', msg); },
        LogPrint(msg) { console.log(msg); },
        LogTrace(msg) { console.trace(msg); },
        Environment() {
            return Promise.resolve({ platform: 'web', arch: 'browser', runtime: 'web' });
        },
        BrowserOpenURL(url) {
            window.open(url, '_blank');
        },
        // Mock window management functions
        WindowSetTitle(title) { document.title = title; },
        WindowFullscreen() {
            if (document.documentElement.requestFullscreen) {
                document.documentElement.requestFullscreen();
            }
        },
        WindowUnfullscreen() {
            if (document.exitFullscreen) {
                document.exitFullscreen();
            }
        },
        WindowIsFullscreen() { return !!document.fullscreenElement; },
        WindowHide() { console.log('WindowHide called (no-op in web)'); },
        WindowShow() { console.log('WindowShow called (no-op in web)'); },
        WindowMaximise() { console.log('WindowMaximise called (no-op in web)'); },
        WindowUnmaximise() { console.log('WindowUnmaximise called (no-op in web)'); },
        WindowToggleMaximise() { console.log('WindowToggleMaximise called (no-op in web)'); },
        WindowMinimise() { console.log('WindowMinimise called (no-op in web)'); },
        WindowUnminimise() { console.log('WindowUnminimise called (no-op in web)'); },
        WindowIsMaximised() { return false; },
        WindowIsMinimised() { return false; },
        WindowIsNormal() { return true; },
        WindowSetAlwaysOnTop(b) { console.log('WindowSetAlwaysOnTop called (no-op in web)', b); },
        WindowSetPosition(x, y) { console.log('WindowSetPosition called (no-op in web)', x, y); },
        WindowGetPosition() { return Promise.resolve({ x: 0, y: 0 }); },
        WindowSetSize(w, h) { console.log('WindowSetSize called (no-op in web)', w, h); },
        WindowGetSize() { return Promise.resolve({ w: window.innerWidth, h: window.innerHeight }); },
        WindowSetMinSize(w, h) { console.log('WindowSetMinSize called (no-op in web)', w, h); },
        WindowSetMaxSize(w, h) { console.log('WindowSetMaxSize called (no-op in web)', w, h); },
        WindowCenter() { console.log('WindowCenter called (no-op in web)'); },
        WindowSetBackgroundColour(r, g, b, a) { console.log('WindowSetBackgroundColour called (no-op in web)'); },
        WindowSetSystemDefaultTheme() { console.log('WindowSetSystemDefaultTheme called (no-op in web)'); },
        WindowSetLightTheme() { console.log('WindowSetLightTheme called (no-op in web)'); },
        WindowSetDarkTheme() { console.log('WindowSetDarkTheme called (no-op in web)'); },
        Quit() { console.log('Quit called (no-op in web)'); },
        Hide() { console.log('Hide called (no-op in web)'); },
        Show() { console.log('Show called (no-op in web)'); },
        ClipboardGetText() { return Promise.resolve(''); },
        ClipboardSetText(text) { console.log('ClipboardSetText called (no-op in web)', text); return Promise.resolve(true); },
        OnFileDrop(callback, useDropTarget) { console.log('OnFileDrop called (no-op in web)'); },
        OnFileDropOff() { console.log('OnFileDropOff called (no-op in web)'); },
        CanResolveFilePaths() { return Promise.resolve(false); },
        ResolveFilePaths(files) { return Promise.resolve(files); },
        ScreenGetAll() { return Promise.resolve([]); }
    };
}
