import { useCallback, useEffect } from "react";
import authApi from "@/services/authApi";
import { useNavigate } from "react-router-dom";

export default function Home() {
    const navigate = useNavigate();

    const redirect = useCallback(async () => {
        try {
            const res = await authApi.checkSetup();
            if (res.data.success && res.data.data.setupRequired) {
                navigate('/setup', { replace: true });
                return;
            }
        } catch {
            // ignore
        }
        navigate('/signin', { replace: true });
    }, [navigate]);

    useEffect(() => {
        redirect();
    }, [redirect]);

    return null;
}