'use client';

import { PlusIcon } from 'lucide-react';
import { useRef } from 'react';

import { ChatEmpty } from '@/components/chat/chat-empty';
import { ChatTurn } from '@/components/chat/chat-turn';
import { Composer } from '@/components/chat/composer';
import { useChatThread } from '@/components/chat/use-chat-thread';
import { RequireAuth } from '@/components/RequireAuth';
import { TopBarActions } from '@/components/top-bar';
import { Button } from '@/components/ui/button';
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from '@/components/ui/message-scroller';

function ChatWorkspace() {
  const { turns, busy, send, stop, reset } = useChatThread();
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  function newChat() {
    reset();
    textareaRef.current?.focus();
  }

  return (
    <div
      data-layout='fill'
      className='flex min-h-0 flex-1 flex-col gap-3'
    >
      <TopBarActions>
        <Button
          type='button'
          variant='surface'
          size='pill'
          onClick={newChat}
        >
          <PlusIcon strokeWidth={1.7} />
          <span className='max-narrow:sr-only'>New chat</span>
        </Button>
      </TopBarActions>

      {turns.length === 0 ? (
        <div className='min-h-0 flex-1 overflow-y-auto'>
          <ChatEmpty onAsk={(question) => void send(question)} />
        </div>
      ) : (
        <MessageScrollerProvider autoScroll>
          <h1 className='sr-only'>Chat</h1>
          <MessageScroller className='min-h-0 flex-1'>
            <MessageScrollerViewport
              aria-label='Conversation'
              className='px-1.5 pt-1 pb-4'
            >
              <MessageScrollerContent className='mx-auto w-full max-w-190 gap-5.5'>
                {turns.map((turn) => (
                  <MessageScrollerItem
                    key={turn.id}
                    messageId={turn.id}
                  >
                    <ChatTurn turn={turn} />
                  </MessageScrollerItem>
                ))}
              </MessageScrollerContent>
            </MessageScrollerViewport>
            <MessageScrollerButton
              variant='surface'
              size='round'
              className='shadow-pop'
            />
          </MessageScroller>
        </MessageScrollerProvider>
      )}

      <Composer
        textareaRef={textareaRef}
        busy={busy}
        onSend={(question) => void send(question)}
        onStop={stop}
      />
    </div>
  );
}

export default function ChatPage() {
  return (
    <RequireAuth>
      <ChatWorkspace />
    </RequireAuth>
  );
}
