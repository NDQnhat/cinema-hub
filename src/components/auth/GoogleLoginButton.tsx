import React, { useEffect, useRef, useState } from 'react';

interface GoogleCredentialResponse {
  credential?: string;
}

interface GoogleIdApi {
  initialize: (config: {
    client_id: string;
    callback: (response: GoogleCredentialResponse) => void;
  }) => void;
  renderButton: (
    parent: HTMLElement,
    options: {
      theme?: 'outline' | 'filled_blue' | 'filled_black';
      size?: 'large' | 'medium' | 'small';
      width?: number | string;
      text?: 'signin_with' | 'signup_with' | 'continue_with' | 'signin';
      shape?: 'rectangular' | 'pill' | 'circle' | 'square';
      locale?: string;
    }
  ) => void;
}

declare global {
  interface Window {
    google?: {
      accounts?: {
        id?: GoogleIdApi;
      };
    };
  }
}

interface GoogleLoginButtonProps {
  onCredential: (idToken: string) => Promise<void> | void;
  text?: 'signin_with' | 'signup_with' | 'continue_with' | 'signin';
  disabled?: boolean;
}

const GOOGLE_GSI_SRC = 'https://accounts.google.com/gsi/client';

const GoogleLoginButton: React.FC<GoogleLoginButtonProps> = ({
  onCredential,
  text = 'continue_with',
  disabled = false,
}) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const onCredentialRef = useRef(onCredential);
  const clientId = import.meta.env.VITE_GOOGLE_CLIENT_ID as string | undefined;
  const [gsiReady, setGsiReady] = useState(Boolean(window.google?.accounts?.id));

  useEffect(() => {
    onCredentialRef.current = onCredential;
  }, [onCredential]);

  useEffect(() => {
    if (!clientId) return;

    const initButton = () => {
      const idApi = window.google?.accounts?.id;
      if (!idApi || !containerRef.current) return;
      idApi.initialize({
        client_id: clientId,
        callback: (response) => {
          if (response?.credential) {
            void onCredentialRef.current(response.credential);
          }
        },
      });
      containerRef.current.innerHTML = '';
      idApi.renderButton(containerRef.current, {
        theme: 'filled_black',
        size: 'large',
        text,
        shape: 'rectangular',
        width: '100%',
        locale: 'vi',
      });
      setGsiReady(true);
    };

    if (window.google?.accounts?.id) {
      initButton();
      return;
    }

    let script = document.querySelector<HTMLScriptElement>(`script[src="${GOOGLE_GSI_SRC}"]`);
    if (!script) {
      script = document.createElement('script');
      script.src = GOOGLE_GSI_SRC;
      script.async = true;
      script.defer = true;
      document.head.appendChild(script);
    }

    const handleLoad = () => initButton();
    script.addEventListener('load', handleLoad);
    return () => script?.removeEventListener('load', handleLoad);
  }, [clientId, text]);

  if (!clientId) {
    return (
      <div className="rounded-xl border border-dark-700 bg-dark-900/60 px-4 py-2.5 text-center text-xs text-dark-400">
        Đăng nhập Google chưa được cấu hình (<code className="text-dark-300">VITE_GOOGLE_CLIENT_ID</code>)
      </div>
    );
  }

  return (
    <div className={disabled ? 'pointer-events-none opacity-60' : ''}>
      <div ref={containerRef} className="min-h-[44px] flex items-center justify-center rounded-xl overflow-hidden" />
      {!gsiReady && (
        <div className="text-center text-xs text-dark-400 mt-1">Đang tải nút đăng nhập Google...</div>
      )}
    </div>
  );
};

export default GoogleLoginButton;
