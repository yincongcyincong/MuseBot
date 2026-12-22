import { useEffect } from "react";

export function useListRefresh(load, intervalMs = 0) {
    useEffect(() => {
        if (!load) return;
        const controller = new AbortController();
        const refresh = () => load(controller.signal);
        refresh();
        const timer = intervalMs ? setInterval(refresh, intervalMs) : null;

        return () => {
            if (timer !== null) clearInterval(timer);
            controller.abort();
        };
    }, [load, intervalMs]);
}
