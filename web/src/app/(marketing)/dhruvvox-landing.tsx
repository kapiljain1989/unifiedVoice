"use client";

import { useState, useEffect, useRef } from "react";
import { ArrowRight, Star, Play } from "lucide-react";

function SoundWave({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 200 60" className={className} preserveAspectRatio="none">
      <defs>
        <linearGradient id="waveGrad" x1="0%" y1="0%" x2="100%" y2="0%">
          <stop offset="0%" stopColor="#f59e0b" stopOpacity="0" />
          <stop offset="30%" stopColor="#f59e0b" stopOpacity="0.6" />
          <stop offset="50%" stopColor="#fbbf24" stopOpacity="1" />
          <stop offset="70%" stopColor="#f59e0b" stopOpacity="0.6" />
          <stop offset="100%" stopColor="#f59e0b" stopOpacity="0" />
        </linearGradient>
      </defs>
      {[0, 1, 2, 3, 4].map((i) => (
        <rect
          key={i}
          x={85 + i * 8}
          y={30 - (i === 2 ? 20 : i % 2 === 0 ? 12 : 16)}
          width="3"
          rx="1.5"
          height={(i === 2 ? 40 : i % 2 === 0 ? 24 : 32)}
          fill="url(#waveGrad)"
          className="animate-pulse"
          style={{ animationDelay: `${i * 150}ms`, animationDuration: "1.2s" }}
        />
      ))}
    </svg>
  );
}

function FloatingOrb({ delay, size, x, y, color }: { delay: number; size: number; x: string; y: string; color: string }) {
  return (
    <div
      className="absolute rounded-full blur-[80px] animate-float opacity-30"
      style={{
        width: size,
        height: size,
        left: x,
        top: y,
        background: color,
        animationDelay: `${delay}s`,
        animationDuration: "8s",
      }}
    />
  );
}

function useInView(threshold = 0.2) {
  const ref = useRef<HTMLDivElement>(null);
  const [inView, setInView] = useState(false);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const obs = new IntersectionObserver(([e]) => { if (e.isIntersecting) setInView(true); }, { threshold });
    obs.observe(el);
    return () => obs.disconnect();
  }, [threshold]);
  return { ref, inView };
}

function AnimatedCounter({ target, suffix = "", duration = 2000 }: { target: number; suffix?: string; duration?: number }) {
  const { ref, inView } = useInView();
  const [count, setCount] = useState(0);
  useEffect(() => {
    if (!inView) return;
    let start = 0;
    const step = target / (duration / 16);
    const timer = setInterval(() => {
      start += step;
      if (start >= target) { setCount(target); clearInterval(timer); }
      else setCount(Math.floor(start * 10) / 10);
    }, 16);
    return () => clearInterval(timer);
  }, [inView, target, duration]);
  return <span ref={ref}>{count % 1 === 0 ? count : count.toFixed(1)}{suffix}</span>;
}

function ConstellationBg() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    let animId: number;
    const stars: { x: number; y: number; vx: number; vy: number; r: number; brightness: number }[] = [];

    const resize = () => { canvas.width = canvas.offsetWidth * 2; canvas.height = canvas.offsetHeight * 2; };
    resize();
    window.addEventListener("resize", resize);

    for (let i = 0; i < 80; i++) {
      stars.push({
        x: Math.random() * canvas.width,
        y: Math.random() * canvas.height,
        vx: (Math.random() - 0.5) * 0.3,
        vy: (Math.random() - 0.5) * 0.3,
        r: Math.random() * 1.5 + 0.5,
        brightness: Math.random(),
      });
    }

    const draw = () => {
      ctx.clearRect(0, 0, canvas.width, canvas.height);

      for (let i = 0; i < stars.length; i++) {
        const s = stars[i];
        s.x += s.vx;
        s.y += s.vy;
        s.brightness = 0.3 + Math.sin(Date.now() * 0.001 + i) * 0.3;
        if (s.x < 0) s.x = canvas.width;
        if (s.x > canvas.width) s.x = 0;
        if (s.y < 0) s.y = canvas.height;
        if (s.y > canvas.height) s.y = 0;

        ctx.beginPath();
        ctx.arc(s.x, s.y, s.r, 0, Math.PI * 2);
        ctx.fillStyle = `rgba(251, 191, 36, ${s.brightness})`;
        ctx.fill();

        for (let j = i + 1; j < stars.length; j++) {
          const dx = stars[j].x - s.x;
          const dy = stars[j].y - s.y;
          const dist = Math.sqrt(dx * dx + dy * dy);
          if (dist < 120) {
            ctx.beginPath();
            ctx.moveTo(s.x, s.y);
            ctx.lineTo(stars[j].x, stars[j].y);
            ctx.strokeStyle = `rgba(251, 191, 36, ${0.06 * (1 - dist / 120)})`;
            ctx.lineWidth = 0.5;
            ctx.stroke();
          }
        }
      }
      animId = requestAnimationFrame(draw);
    };
    draw();
    return () => { cancelAnimationFrame(animId); window.removeEventListener("resize", resize); };
  }, []);

  return <canvas ref={canvasRef} className="absolute inset-0 w-full h-full" style={{ opacity: 0.6 }} />;
}

function VoiceWaveform() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    canvas.width = 800;
    canvas.height = 200;
    let animId: number;

    const draw = () => {
      ctx.clearRect(0, 0, 800, 200);
      const t = Date.now() * 0.002;

      for (let layer = 0; layer < 3; layer++) {
        ctx.beginPath();
        ctx.moveTo(0, 100);
        for (let x = 0; x <= 800; x += 2) {
          const y = 100
            + Math.sin(x * 0.008 + t + layer) * (20 + layer * 8)
            + Math.sin(x * 0.02 + t * 1.5) * (8 - layer * 2)
            + Math.sin(x * 0.005 + t * 0.7) * 15;
          ctx.lineTo(x, y);
        }
        const alpha = [0.4, 0.25, 0.12][layer];
        const width = [2.5, 1.5, 1][layer];
        ctx.strokeStyle = `rgba(251, 191, 36, ${alpha})`;
        ctx.lineWidth = width;
        ctx.stroke();
      }
      animId = requestAnimationFrame(draw);
    };
    draw();
    return () => cancelAnimationFrame(animId);
  }, []);

  return <canvas ref={canvasRef} className="w-full h-[200px] opacity-80" />;
}

const features = [
  {
    title: "Real-Time Transcription",
    description: "Live speech-to-text streaming with sub-300ms latency. Every syllable, every nuance.",
    gradient: "from-amber-500/20 to-orange-500/10",
    metric: "<300ms",
    metricLabel: "latency",
  },
  {
    title: "22+ Indian Languages",
    description: "Hindi, English, Tamil, Telugu, Bengali, Marathi — code-switching handled natively.",
    gradient: "from-blue-500/20 to-cyan-500/10",
    metric: "22+",
    metricLabel: "languages",
  },
  {
    title: "Telephony Native",
    description: "SIPREC, SIP trunking, IVR. Built for noisy 8kHz lines, not clean studio audio.",
    gradient: "from-emerald-500/20 to-teal-500/10",
    metric: "8kHz",
    metricLabel: "optimized",
  },
  {
    title: "AI Insights Engine",
    description: "Sentiment, intent, compliance, summarization — powered by frontier LLMs in real time.",
    gradient: "from-purple-500/20 to-pink-500/10",
    metric: "5s",
    metricLabel: "to insight",
  },
];

export default function DhruvVoxLanding() {
  const [email, setEmail] = useState("");
  const [activeFeature, setActiveFeature] = useState(0);
  const hero = useInView(0.1);
  const feat = useInView(0.1);
  const how = useInView(0.1);
  const stats = useInView(0.1);
  const cta = useInView(0.1);

  useEffect(() => {
    const timer = setInterval(() => setActiveFeature((p) => (p + 1) % features.length), 4000);
    return () => clearInterval(timer);
  }, []);

  return (
    <div className="min-h-screen bg-[#060a14] text-white overflow-hidden">
      <style>{`
        @keyframes float {
          0%, 100% { transform: translateY(0px) scale(1); }
          50% { transform: translateY(-30px) scale(1.05); }
        }
        @keyframes slideUp {
          from { opacity: 0; transform: translateY(40px); }
          to { opacity: 1; transform: translateY(0); }
        }
        @keyframes slideIn {
          from { opacity: 0; transform: translateX(-30px); }
          to { opacity: 1; transform: translateX(0); }
        }
        @keyframes fadeIn {
          from { opacity: 0; }
          to { opacity: 1; }
        }
        @keyframes shimmer {
          0% { background-position: -200% center; }
          100% { background-position: 200% center; }
        }
        @keyframes morphBlob {
          0%, 100% { border-radius: 60% 40% 30% 70% / 60% 30% 70% 40%; }
          25% { border-radius: 30% 60% 70% 40% / 50% 60% 30% 60%; }
          50% { border-radius: 50% 60% 30% 60% / 30% 60% 70% 40%; }
          75% { border-radius: 60% 40% 60% 30% / 60% 40% 30% 70%; }
        }
        .animate-float { animation: float 8s ease-in-out infinite; }
        .animate-slideUp { animation: slideUp 0.8s ease-out forwards; }
        .animate-slideIn { animation: slideIn 0.6s ease-out forwards; }
        .animate-fadeIn { animation: fadeIn 1s ease-out forwards; }
        .animate-morphBlob { animation: morphBlob 12s ease-in-out infinite; }
        .shimmer-text {
          background: linear-gradient(90deg, #fbbf24 0%, #f59e0b 25%, #fff 50%, #f59e0b 75%, #fbbf24 100%);
          background-size: 200% auto;
          -webkit-background-clip: text;
          -webkit-text-fill-color: transparent;
          background-clip: text;
          animation: shimmer 4s linear infinite;
        }
        .glass { background: rgba(255,255,255,0.03); backdrop-filter: blur(20px); border: 1px solid rgba(255,255,255,0.06); }
        .feature-card { transition: all 0.5s cubic-bezier(0.4, 0, 0.2, 1); }
        .feature-card:hover { transform: translateY(-4px); }
      `}</style>

      {/* Nav */}
      <nav className="fixed top-0 left-0 right-0 z-50 glass">
        <div className="flex items-center justify-between px-6 md:px-10 py-4 max-w-7xl mx-auto">
          <div className="flex items-center gap-2.5">
            <div className="relative w-9 h-9">
              <Star className="w-9 h-9 text-amber-400 fill-amber-400/80" />
              <div className="absolute inset-0 w-9 h-9 bg-amber-400/30 rounded-full blur-md" />
            </div>
            <span className="text-xl font-bold tracking-tight">
              Dhruv<span className="text-amber-400">Vox</span>
            </span>
          </div>
          <div className="hidden md:flex items-center gap-8 text-[13px] text-gray-400 font-medium">
            <a href="#features" className="hover:text-amber-400 transition-colors duration-300">Features</a>
            <a href="#how" className="hover:text-amber-400 transition-colors duration-300">How It Works</a>
            <a href="#pricing" className="hover:text-amber-400 transition-colors duration-300">Pricing</a>
          </div>
          <button className="relative group px-5 py-2 rounded-full text-sm font-semibold overflow-hidden">
            <div className="absolute inset-0 bg-gradient-to-r from-amber-500 to-amber-400 group-hover:from-amber-400 group-hover:to-amber-300 transition-all duration-300" />
            <span className="relative text-black">Get Early Access</span>
          </button>
        </div>
      </nav>

      {/* Hero */}
      <section ref={hero.ref} className="relative min-h-screen flex items-center justify-center pt-20">
        <ConstellationBg />

        <FloatingOrb delay={0} size={400} x="10%" y="20%" color="radial-gradient(circle, rgba(245,158,11,0.3), transparent)" />
        <FloatingOrb delay={3} size={300} x="70%" y="60%" color="radial-gradient(circle, rgba(59,130,246,0.15), transparent)" />
        <FloatingOrb delay={6} size={250} x="50%" y="10%" color="radial-gradient(circle, rgba(168,85,247,0.12), transparent)" />

        <div className="absolute top-1/3 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[500px] h-[500px] bg-amber-500/8 animate-morphBlob blur-[100px]" />

        <div className={`relative z-10 max-w-5xl mx-auto px-6 text-center ${hero.inView ? "animate-slideUp" : "opacity-0"}`}>
          <div className="inline-flex items-center gap-2.5 glass rounded-full px-5 py-2 mb-10">
            <span className="w-2 h-2 bg-emerald-400 rounded-full animate-pulse" />
            <span className="text-[13px] text-gray-300 font-medium tracking-wide">Now in Private Beta</span>
          </div>

          <h1 className="text-5xl sm:text-6xl md:text-8xl font-bold leading-[0.95] tracking-tight">
            <span className="block text-white/90">The Future</span>
            <span className="block text-white/90 mt-2">Speaks.</span>
            <span className="block mt-4 shimmer-text">DhruvVox Listens.</span>
          </h1>

          <p className="mt-8 text-base md:text-lg text-gray-400 max-w-xl mx-auto leading-relaxed font-light">
            Voice intelligence that understands every Indian language,
            every accent, every conversation — in real time.
          </p>

          <div className="mt-12 flex flex-col sm:flex-row items-center justify-center gap-4">
            <div className="flex items-center glass rounded-full overflow-hidden pr-1.5 pl-1">
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="Your work email"
                className="bg-transparent px-5 py-3.5 text-white placeholder-gray-500 outline-none w-64 text-sm"
              />
              <button className="bg-gradient-to-r from-amber-500 to-amber-400 text-black px-6 py-2.5 rounded-full font-semibold text-sm hover:shadow-lg hover:shadow-amber-500/25 transition-all duration-300 flex items-center gap-2 whitespace-nowrap">
                Request Demo <ArrowRight className="w-4 h-4" />
              </button>
            </div>
          </div>

          <div className="mt-20">
            <VoiceWaveform />
          </div>
        </div>
      </section>

      {/* Scrolling Ticker */}
      <div className="relative border-y border-white/5 py-5 overflow-hidden">
        <div className="flex animate-[scroll_20s_linear_infinite] whitespace-nowrap">
          {[...Array(2)].map((_, rep) => (
            <div key={rep} className="flex items-center gap-12 px-6">
              {["Banking", "Insurance", "Telecom", "Healthcare", "BPO", "E-Commerce", "Government", "Fintech"].map((s) => (
                <span key={`${rep}-${s}`} className="text-sm text-gray-500 font-medium tracking-wide flex items-center gap-3">
                  <span className="w-1.5 h-1.5 bg-amber-400/40 rounded-full" />
                  {s}
                </span>
              ))}
            </div>
          ))}
        </div>
        <style>{`@keyframes scroll { from { transform: translateX(0); } to { transform: translateX(-50%); } }`}</style>
      </div>

      {/* Features */}
      <section id="features" ref={feat.ref} className="relative py-32">
        <div className="max-w-7xl mx-auto px-6">
          <div className={`text-center mb-20 ${feat.inView ? "animate-slideUp" : "opacity-0"}`}>
            <span className="text-amber-400 text-sm font-semibold tracking-widest uppercase">Capabilities</span>
            <h2 className="mt-4 text-4xl md:text-5xl font-bold tracking-tight">
              Every voice.<br />
              <span className="text-gray-500">Perfectly understood.</span>
            </h2>
          </div>

          <div className="grid lg:grid-cols-2 gap-6">
            {features.map((f, i) => (
              <div
                key={f.title}
                onClick={() => setActiveFeature(i)}
                className={`feature-card relative glass rounded-2xl p-8 cursor-pointer overflow-hidden ${
                  activeFeature === i ? "ring-1 ring-amber-400/30" : ""
                } ${feat.inView ? "animate-slideIn" : "opacity-0"}`}
                style={{ animationDelay: `${i * 150}ms` }}
              >
                <div className={`absolute inset-0 bg-gradient-to-br ${f.gradient} opacity-0 transition-opacity duration-500 ${activeFeature === i ? "opacity-100" : ""}`} />
                <div className="relative z-10">
                  <div className="flex items-start justify-between mb-4">
                    <h3 className="text-lg font-semibold">{f.title}</h3>
                    <div className="text-right">
                      <div className="text-2xl font-bold text-amber-400">{f.metric}</div>
                      <div className="text-[11px] text-gray-500 uppercase tracking-wider">{f.metricLabel}</div>
                    </div>
                  </div>
                  <p className="text-sm text-gray-400 leading-relaxed">{f.description}</p>
                  <div className={`mt-4 h-0.5 bg-gradient-to-r from-amber-400/60 to-transparent transition-all duration-500 ${activeFeature === i ? "w-full" : "w-0"}`} />
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* How It Works */}
      <section id="how" ref={how.ref} className="relative py-32">
        <div className="absolute inset-0 bg-gradient-to-b from-transparent via-amber-500/[0.02] to-transparent" />
        <div className="max-w-5xl mx-auto px-6 relative z-10">
          <div className={`text-center mb-20 ${how.inView ? "animate-slideUp" : "opacity-0"}`}>
            <span className="text-amber-400 text-sm font-semibold tracking-widest uppercase">How It Works</span>
            <h2 className="mt-4 text-4xl md:text-5xl font-bold tracking-tight">
              Voice to value.<br />
              <span className="text-gray-500">Three steps.</span>
            </h2>
          </div>

          <div className="relative">
            <div className="hidden md:block absolute top-[72px] left-[16%] right-[16%] h-px bg-gradient-to-r from-transparent via-amber-400/30 to-transparent" />

            <div className="grid md:grid-cols-3 gap-12">
              {[
                { num: "01", title: "Connect", desc: "Plug into your existing telephony, IVR, or contact center. Zero hardware changes. Live in hours, not months.", icon: "plug" },
                { num: "02", title: "Understand", desc: "AI transcribes in real time, detects language, identifies speakers, and extracts meaning from every word.", icon: "brain" },
                { num: "03", title: "Act", desc: "Instant insights, live agent coaching, automated compliance checks, and intelligent workflow triggers.", icon: "zap" },
              ].map((step, i) => (
                <div
                  key={step.num}
                  className={`text-center ${how.inView ? "animate-slideUp" : "opacity-0"}`}
                  style={{ animationDelay: `${i * 200}ms` }}
                >
                  <div className="relative inline-flex items-center justify-center w-16 h-16 mb-6">
                    <div className="absolute inset-0 bg-amber-400/10 rounded-2xl rotate-45" />
                    <span className="relative text-amber-400 font-bold text-lg">{step.num}</span>
                  </div>
                  <h3 className="text-xl font-bold mb-3">{step.title}</h3>
                  <p className="text-sm text-gray-400 leading-relaxed">{step.desc}</p>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* Stats */}
      <section ref={stats.ref} className="py-24">
        <div className={`max-w-5xl mx-auto px-6 ${stats.inView ? "animate-fadeIn" : "opacity-0"}`}>
          <div className="glass rounded-3xl p-12 md:p-16">
            <div className="grid grid-cols-2 md:grid-cols-4 gap-10 text-center">
              {[
                { target: 99.2, suffix: "%", label: "Accuracy" },
                { target: 300, suffix: "ms", label: "Latency", prefix: "<" },
                { target: 22, suffix: "+", label: "Languages" },
                { target: 99.9, suffix: "%", label: "Uptime" },
              ].map((s) => (
                <div key={s.label}>
                  <div className="text-3xl md:text-4xl font-bold text-amber-400">
                    {s.prefix}<AnimatedCounter target={s.target} suffix={s.suffix} />
                  </div>
                  <div className="mt-2 text-xs text-gray-500 uppercase tracking-widest">{s.label}</div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* Live Demo Preview */}
      <section className="py-24">
        <div className="max-w-5xl mx-auto px-6">
          <div className="glass rounded-3xl overflow-hidden">
            <div className="flex items-center gap-2 px-6 py-4 border-b border-white/5">
              <div className="w-3 h-3 rounded-full bg-red-500/60" />
              <div className="w-3 h-3 rounded-full bg-yellow-500/60" />
              <div className="w-3 h-3 rounded-full bg-green-500/60" />
              <span className="ml-3 text-xs text-gray-500 font-mono">DhruvVox Live Transcription</span>
              <div className="ml-auto flex items-center gap-2">
                <span className="w-2 h-2 bg-red-500 rounded-full animate-pulse" />
                <span className="text-xs text-red-400 font-medium">LIVE</span>
              </div>
            </div>
            <div className="p-8 md:p-12 space-y-6">
              <div className="flex items-start gap-4">
                <div className="w-8 h-8 rounded-full bg-blue-500/20 flex items-center justify-center text-xs text-blue-400 font-bold shrink-0">C</div>
                <div>
                  <div className="text-xs text-gray-500 mb-1">Customer <span className="ml-2 text-amber-400/60">Hindi detected</span></div>
                  <p className="text-gray-300 text-sm leading-relaxed">&quot;Haan, mujhe apne account ka balance check karna hai aur last month ka statement chahiye.&quot;</p>
                  <p className="text-gray-500 text-xs mt-1 italic">&quot;Yes, I need to check my account balance and want last month&apos;s statement.&quot;</p>
                </div>
              </div>
              <div className="flex items-start gap-4">
                <div className="w-8 h-8 rounded-full bg-emerald-500/20 flex items-center justify-center text-xs text-emerald-400 font-bold shrink-0">A</div>
                <div>
                  <div className="text-xs text-gray-500 mb-1">Agent <span className="ml-2 text-emerald-400/60">English detected</span></div>
                  <p className="text-gray-300 text-sm leading-relaxed">&quot;Sure, I can help you with that. Let me pull up your account details. Can you confirm your registered mobile number?&quot;</p>
                </div>
              </div>
              <div className="flex items-start gap-4">
                <div className="w-8 h-8 rounded-full bg-purple-500/20 flex items-center justify-center text-xs text-purple-400 font-bold shrink-0">AI</div>
                <div>
                  <div className="text-xs text-gray-500 mb-1">DhruvVox Insight</div>
                  <div className="flex flex-wrap gap-2 mt-1">
                    <span className="px-2.5 py-1 rounded-full bg-amber-400/10 text-amber-400 text-xs font-medium">Intent: Account Inquiry</span>
                    <span className="px-2.5 py-1 rounded-full bg-emerald-400/10 text-emerald-400 text-xs font-medium">Sentiment: Neutral</span>
                    <span className="px-2.5 py-1 rounded-full bg-blue-400/10 text-blue-400 text-xs font-medium">Language: Hindi + English</span>
                  </div>
                </div>
              </div>
              <SoundWave className="w-full h-8 mt-4 opacity-40" />
            </div>
          </div>
        </div>
      </section>

      {/* CTA */}
      <section ref={cta.ref} className="py-32 relative">
        <div className="absolute inset-0 bg-gradient-to-t from-amber-500/[0.04] to-transparent" />
        <div className={`max-w-3xl mx-auto px-6 text-center relative z-10 ${cta.inView ? "animate-slideUp" : "opacity-0"}`}>
          <div className="relative inline-block mb-8">
            <Star className="w-16 h-16 text-amber-400 fill-amber-400/30" />
            <div className="absolute inset-0 w-16 h-16 bg-amber-400/20 rounded-full blur-xl" />
          </div>
          <h2 className="text-4xl md:text-5xl font-bold tracking-tight">
            Ready to hear what<br />you&apos;ve been missing?
          </h2>
          <p className="mt-6 text-gray-400 max-w-md mx-auto leading-relaxed">
            Join the private beta. Transform every conversation into intelligence.
          </p>
          <div className="mt-10 flex flex-col sm:flex-row items-center justify-center gap-4">
            <button className="group relative px-8 py-3.5 rounded-full font-semibold text-sm overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-r from-amber-500 to-amber-400 group-hover:shadow-lg group-hover:shadow-amber-500/30 transition-all duration-300" />
              <span className="relative text-black flex items-center gap-2">
                Schedule a Demo <ArrowRight className="w-4 h-4 group-hover:translate-x-1 transition-transform" />
              </span>
            </button>
            <button className="flex items-center gap-2 px-8 py-3.5 rounded-full glass text-sm font-semibold hover:bg-white/[0.06] transition-all duration-300">
              <Play className="w-4 h-4 text-amber-400" /> Watch 2-Min Demo
            </button>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-white/5 py-16">
        <div className="max-w-7xl mx-auto px-6">
          <div className="flex flex-col md:flex-row items-center justify-between gap-8">
            <div className="flex items-center gap-2.5">
              <Star className="w-7 h-7 text-amber-400 fill-amber-400/80" />
              <span className="text-lg font-bold">Dhruv<span className="text-amber-400">Vox</span></span>
            </div>
            <p className="text-sm text-gray-500 font-light">The Future Speaks. DhruvVox Listens.</p>
            <div className="flex items-center gap-6 text-sm text-gray-500">
              <a href="#" className="hover:text-amber-400 transition-colors">Privacy</a>
              <a href="#" className="hover:text-amber-400 transition-colors">Terms</a>
              <a href="#" className="hover:text-amber-400 transition-colors">Security</a>
            </div>
          </div>
          <div className="mt-10 text-center text-xs text-gray-700">
            &copy; 2026 DhruvVox AI Pvt. Ltd. Made in India.
          </div>
        </div>
      </footer>
    </div>
  );
}
