import React, { useState, useRef, useEffect, useCallback } from 'react';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import './App.css';

interface Message {
  role: 'user' | 'assistant';
  content: string;
}

const API_BASE = process.env.REACT_APP_API_URL || '';

function useChat() {
  const [messages, setMessages] = useState<Message[]>([]);
  const [streaming, setStreaming] = useState(false);
  const [streamingContent, setStreamingContent] = useState('');

  const send = useCallback(async (userInput: string) => {
    const newMessages: Message[] = [...messages, { role: 'user', content: userInput }];
    setMessages(newMessages);
    setStreaming(true);
    setStreamingContent('');

    try {
      const res = await fetch(`${API_BASE}/api/chat`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ messages: newMessages }),
      });

      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      if (!res.body) throw new Error('No response body');

      const reader = res.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';
      let assembled = '';

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop() ?? '';

        for (const line of lines) {
          if (!line.startsWith('data: ')) continue;
          const data = line.slice(6);
          if (data === '[DONE]') break;
          try {
            const text: string = JSON.parse(data);
            assembled += text;
            setStreamingContent(assembled);
          } catch {
            // skip malformed
          }
        }
      }

      setMessages(prev => [...prev, { role: 'assistant', content: assembled }]);
    } catch (err) {
      setMessages(prev => [
        ...prev,
        { role: 'assistant', content: `⚠️ Error: ${(err as Error).message}` },
      ]);
    } finally {
      setStreaming(false);
      setStreamingContent('');
    }
  }, [messages]);

  return { messages, streaming, streamingContent, send };
}

function MarkdownContent({ content }: { content: string }) {
  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        table: ({ children }) => (
          <div className="table-wrapper">
            <table>{children}</table>
          </div>
        ),
        code: ({ inline, children, ...props }: any) =>
          inline ? (
            <code className="inline-code" {...props}>{children}</code>
          ) : (
            <pre className="code-block"><code {...props}>{children}</code></pre>
          ),
      }}
    >
      {content}
    </ReactMarkdown>
  );
}

export default function App() {
  const { messages, streaming, streamingContent, send } = useChat();
  const [input, setInput] = useState('');
  const [initialized, setInitialized] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);

  // Auto-greet on mount
  useEffect(() => {
    if (!initialized) {
      setInitialized(true);
      send('Hello, I am ready to begin my technical interview.');
    }
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, streamingContent]);

  const handleSubmit = () => {
    const trimmed = input.trim();
    if (!trimmed || streaming) return;
    setInput('');
    send(trimmed);
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSubmit();
    }
  };

  return (
    <div className="app">
      <header className="header">
        <div className="header-left">
          <span className="header-logo">⬡</span>
          <div>
            <div className="header-title">INTERVIEW ASSISTANT</div>
            <div className="header-sub">Infrastructure · SRE · Platform Engineering</div>
          </div>
        </div>
        <div className="header-status">
          <span className={`status-dot ${streaming ? 'active' : 'idle'}`} />
          {streaming ? 'PROCESSING' : 'READY'}
        </div>
      </header>

      <main className="chat-area">
        {messages.length === 0 && !streaming && (
          <div className="splash">
            <div className="splash-icon">⬡</div>
            <div className="splash-text">Initializing interview session...</div>
          </div>
        )}

        {messages.map((msg, i) => (
          <div key={i} className={`message message-${msg.role}`}>
            <div className="message-label">
              {msg.role === 'user' ? '▶ CANDIDATE' : '◆ INTERVIEWER'}
            </div>
            <div className="message-body">
              {msg.role === 'assistant' ? (
                <MarkdownContent content={msg.content} />
              ) : (
                <p>{msg.content}</p>
              )}
            </div>
          </div>
        ))}

        {streaming && streamingContent && (
          <div className="message message-assistant">
            <div className="message-label">◆ INTERVIEWER</div>
            <div className="message-body">
              <MarkdownContent content={streamingContent} />
              <span className="cursor-blink">▌</span>
            </div>
          </div>
        )}

        {streaming && !streamingContent && (
          <div className="message message-assistant">
            <div className="message-label">◆ INTERVIEWER</div>
            <div className="message-body thinking">
              <span className="dot" /><span className="dot" /><span className="dot" />
            </div>
          </div>
        )}

        <div ref={bottomRef} />
      </main>

      <footer className="input-area">
        <div className="input-wrapper">
          <span className="input-prompt">{'>'}</span>
          <textarea
            ref={inputRef}
            className="input-field"
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Type your response... (Enter to send, Shift+Enter for newline)"
            rows={1}
            disabled={streaming}
          />
          <button
            className={`send-btn ${streaming ? 'disabled' : ''}`}
            onClick={handleSubmit}
            disabled={streaming || !input.trim()}
          >
            {streaming ? '⏳' : '⏎ SEND'}
          </button>
        </div>
        <div className="input-hint">
          Stage your response clearly · Use technical terminology · Push back if needed
        </div>
      </footer>
    </div>
  );
}
