import React, { useState, useEffect } from "react";
import { UserContext } from "./useUser.js";

export function UserProvider({ children }) {
    const [user, setUser] = useState(null);
    const [isLoading, setIsLoading] = useState(true);

    useEffect(() => {
        async function checkAuth() {
            try {
                const response = await fetch("/user/me", {
                    credentials: "include",
                });

                if (response.ok) {
                    const data = await response.json();
                    if (data?.code === 0) {
                        setUser(data.data);
                    } else {
                        setUser(null);
                    }
                } else {
                    setUser(null);
                }
            } catch {
                setUser(null);
            } finally {
                setIsLoading(false);
            }
        }

        checkAuth();
    }, []);

    const isAuthenticated = !!user;

    return (
        <UserContext.Provider value={{ user, setUser, isAuthenticated, isLoading }}>
            {!isLoading && children}
        </UserContext.Provider>
    );
}
