import type { Config } from 'tailwindcss';

export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        bg: '#09090B',
        'bg-elev': '#0E0E12',
        accent: '#06B6D4',
        'accent-2': '#7C3AED',
        'accent-3': '#3B82F6',
        success: '#22C55E',
        surface: '#18181B',
        border: 'rgba(255, 255, 255, 0.08)',
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', '-apple-system', 'Segoe UI', 'sans-serif'],
        display: ['Geist', 'Inter', 'system-ui', 'sans-serif'],
      },
      backgroundImage: {
        'gradient-brand': 'linear-gradient(135deg, #06B6D4 0%, #3B82F6 50%, #7C3AED 100%)',
        'gradient-success': 'linear-gradient(135deg, #22C55E 0%, #06B6D4 100%)',
        'gradient-text': 'linear-gradient(135deg, #67E8F9 0%, #93C5FD 50%, #C4B5FD 100%)',
        'gradient-mesh':
          'radial-gradient(ellipse 80% 60% at 20% 0%, rgba(6,182,212,0.20), transparent 60%), radial-gradient(ellipse 60% 50% at 80% 0%, rgba(124,58,237,0.18), transparent 60%), radial-gradient(ellipse 50% 40% at 50% 100%, rgba(34,197,94,0.10), transparent 60%)',
        'gradient-card-border':
          'linear-gradient(135deg, rgba(255,255,255,0.14), rgba(255,255,255,0.02) 50%, rgba(255,255,255,0.10))',
        'shimmer': 'linear-gradient(110deg, transparent 30%, rgba(255,255,255,0.18) 50%, transparent 70%)',
      },
      boxShadow: {
        glow: '0 0 0 1px rgba(6,182,212,0.20), 0 8px 24px -8px rgba(6,182,212,0.40)',
        'glow-success': '0 0 0 1px rgba(34,197,94,0.20), 0 8px 24px -8px rgba(34,197,94,0.40)',
        'glow-soft': '0 1px 0 0 rgba(255,255,255,0.04) inset, 0 8px 24px -12px rgba(0,0,0,0.5)',
        'elev-1': '0 1px 0 0 rgba(255,255,255,0.04) inset, 0 4px 12px -4px rgba(0,0,0,0.4)',
        'elev-2': '0 1px 0 0 rgba(255,255,255,0.06) inset, 0 12px 32px -8px rgba(0,0,0,0.5), 0 0 0 1px rgba(255,255,255,0.06)',
        'elev-3': '0 1px 0 0 rgba(255,255,255,0.08) inset, 0 24px 48px -12px rgba(0,0,0,0.6), 0 0 0 1px rgba(255,255,255,0.10), 0 0 32px -8px rgba(6,182,212,0.30)',
      },
      animation: {
        'pulse-once': 'pulse-once 600ms ease-out',
        'fade-in': 'fade-in 200ms ease-out',
        'fade-up': 'fade-up 400ms cubic-bezier(0.16, 1, 0.3, 1)',
        'gradient-shift': 'gradient-shift 8s ease infinite',
        'shimmer-sweep': 'shimmer-sweep 2.4s linear infinite',
        'mesh-drift': 'mesh-drift 20s ease-in-out infinite',
        'border-shine': 'border-shine 6s linear infinite',
        'vote-burst': 'vote-burst 700ms cubic-bezier(0.16, 1, 0.3, 1)',
        'vote-count-pop': 'vote-count-pop 500ms cubic-bezier(0.16, 1, 0.3, 1)',
        'card-rise': 'card-rise 350ms cubic-bezier(0.16, 1, 0.3, 1)',
        'glow-pulse': 'glow-pulse 1.2s ease-out',
        'float-blob': 'float-blob 18s ease-in-out infinite',
      },
      keyframes: {
        'pulse-once': {
          '0%': { transform: 'scale(1)' },
          '50%': { transform: 'scale(1.15)' },
          '100%': { transform: 'scale(1)' },
        },
        'fade-in': {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        'fade-up': {
          '0%': { opacity: '0', transform: 'translateY(8px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' },
        },
        'gradient-shift': {
          '0%, 100%': { backgroundPosition: '0% 50%' },
          '50%': { backgroundPosition: '100% 50%' },
        },
        'shimmer-sweep': {
          '0%': { transform: 'translateX(-120%)' },
          '100%': { transform: 'translateX(120%)' },
        },
        'mesh-drift': {
          '0%, 100%': { transform: 'translate(0, 0) scale(1)' },
          '50%': { transform: 'translate(2%, -2%) scale(1.05)' },
        },
        'border-shine': {
          '0%, 100%': { backgroundPosition: '0% 50%' },
          '50%': { backgroundPosition: '100% 50%' },
        },
        'vote-burst': {
          '0%': { transform: 'scale(1)', boxShadow: '0 0 0 0 rgba(34,197,94,0.55)' },
          '50%': { transform: 'scale(1.08)', boxShadow: '0 0 0 12px rgba(34,197,94,0)' },
          '100%': { transform: 'scale(1)', boxShadow: '0 0 0 0 rgba(34,197,94,0)' },
        },
        'vote-count-pop': {
          '0%': { transform: 'scale(1)' },
          '40%': { transform: 'scale(1.25)' },
          '100%': { transform: 'scale(1)' },
        },
        'card-rise': {
          '0%': { opacity: '0', transform: 'translateY(10px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' },
        },
        'glow-pulse': {
          '0%': { boxShadow: '0 0 0 0 rgba(34,197,94,0.45), 0 0 24px 0 rgba(34,197,94,0.25)' },
          '100%': { boxShadow: '0 0 0 0 rgba(34,197,94,0), 0 0 0 0 rgba(34,197,94,0)' },
        },
        'float-blob': {
          '0%, 100%': { transform: 'translate(0,0) scale(1)' },
          '33%': { transform: 'translate(20px,-30px) scale(1.05)' },
          '66%': { transform: 'translate(-20px,20px) scale(0.95)' },
        },
      },
      transitionTimingFunction: {
        'out-expo': 'cubic-bezier(0.16, 1, 0.3, 1)',
      },
    },
  },
  plugins: [],
} satisfies Config;
