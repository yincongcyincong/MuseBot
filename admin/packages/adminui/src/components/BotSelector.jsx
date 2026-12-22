import React, { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";

const CACHE_BOT_ID_KEY = "lastSelectedBotId";

function BotSelector({ value, onChange }) {
    const [bots, setBots] = useState([]);
    const [searchText, setSearchText] = useState("");
    const [dropdownOpen, setDropdownOpen] = useState(false);
    const wrapperRef = useRef(null);

    const { t } = useTranslation();

    const selectedId = value?.id ?? value;
    const selectedBot = bots.find(bot => bot.id === selectedId);
    const lower = searchText.toLowerCase();
    const filteredBots = lower ? bots.filter(bot =>
        bot.name?.toLowerCase().includes(lower) || bot.address?.toLowerCase().includes(lower)
    ) : bots;

    useEffect(() => {
        const controller = new AbortController();

        async function fetchBots() {
            try {
                const res = await fetch("/bot/online", { signal: controller.signal });
                const data = await res.json();
                if (controller.signal.aborted) return;
                const online = data.data || [];
                setBots(online);
                if (!online.length) localStorage.removeItem(CACHE_BOT_ID_KEY);
            } catch (err) {
                if (controller.signal.aborted) return;
                console.error("Failed to fetch bots:", err);
                localStorage.removeItem(CACHE_BOT_ID_KEY);
            }
        }

        fetchBots();
        return () => controller.abort();
    }, []);

    useEffect(() => {
        if (selectedBot || !bots.length) return;
        const cachedId = localStorage.getItem(CACHE_BOT_ID_KEY);
        const cachedBot = bots.find(bot => String(bot.id) === cachedId);
        if (cachedId && !cachedBot) localStorage.removeItem(CACHE_BOT_ID_KEY);
        onChange(cachedBot ?? bots[0]);
    }, [bots, selectedBot, onChange]);

    useEffect(() => {
        function handleClickOutside(event) {
            if (wrapperRef.current && !wrapperRef.current.contains(event.target)) {
                setDropdownOpen(false);
            }
        }
        document.addEventListener("mousedown", handleClickOutside);
        return () => document.removeEventListener("mousedown", handleClickOutside);
    }, []);

    const handleSelectBot = (bot) => {
        localStorage.setItem(CACHE_BOT_ID_KEY, String(bot.id));

        setSearchText("");
        setDropdownOpen(false);
        onChange(bot);
    };

    return (
        <div className="relative" ref={wrapperRef}>
            <label className="block font-medium text-gray-700 mb-1">{t("bot_choose")}:</label>
            <input
                type="text"
                value={searchText || (selectedBot?.name || selectedBot?.address || "")}
                onChange={(e) => {
                    setSearchText(e.target.value);
                    setDropdownOpen(true);
                }}
                onFocus={() => setDropdownOpen(true)}
                placeholder="Search and select bot"
                className="w-full px-4 py-2 border border-gray-300 rounded shadow-sm focus:outline-none focus:ring focus:border-blue-400"
            />
            {dropdownOpen && (
                <ul className="absolute z-10 mt-1 w-full max-h-48 overflow-auto bg-white border border-gray-300 rounded shadow-lg">
                    {filteredBots.length > 0 ? (
                        filteredBots.map((bot) => (
                            <li
                                key={bot.id}
                                onClick={() => handleSelectBot(bot)}
                                className="px-4 py-2 cursor-pointer hover:bg-blue-100"
                            >
                                {bot.name || bot.address}
                            </li>
                        ))
                    ) : (
                        <li className="px-4 py-2 text-gray-500">No bots found</li>
                    )}
                </ul>
            )}
        </div>
    );
}

export default BotSelector;