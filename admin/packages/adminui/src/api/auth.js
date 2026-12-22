export async function login(username, password) {
    try {
        const response = await fetch("/user/login", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            credentials: "include",
            body: JSON.stringify({ username, password })
        });

        const result = await response.json();

        if (response.ok && result.code === 0) {
            return result.data;
        } else {
            throw new Error(result.message || "登录失败");
        }
    } catch (err) {
        throw new Error(err.message || "网络错误");
    }
}
