import { LogOutIcon } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Avatar, AvatarFallback } from '~/components/ui/avatar';
import { Button } from '~/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '~/components/ui/dropdown-menu';
import { Tooltip, TooltipContent, TooltipTrigger } from '~/components/ui/tooltip';
import { cn } from '~/helpers/cn';
import { preloadedState } from '~/stores/preloaded-state';

function TruncatedText({ text, className }: { text: string; className?: string }) {
  // A callback ref: Base UI types the trigger's ref as a button's, which a
  // `useRef` of the rendered span does not satisfy.
  const label = useRef<HTMLElement | null>(null);
  const [truncated, setTruncated] = useState(false);

  useEffect(() => {
    const element = label.current;
    if (!element) return;
    const measure = () => setTruncated(element.scrollWidth > element.clientWidth);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [text]);

  return (
    <Tooltip disabled={!truncated}>
      <TooltipTrigger
        ref={(element) => {
          label.current = element;
        }}
        // A span, not Base UI's default button: a button inside the menu would
        // nest one interactive element in another.
        render={<span />}
        className={cn('tw:block tw:truncate tw:text-sm tw:text-muted-foreground', className)}
      >
        {text}
      </TooltipTrigger>
      <TooltipContent>{text}</TooltipContent>
    </Tooltip>
  );
}

export function ProfileMenu() {
  const signOutFormRef = useRef<HTMLFormElement>(null);
  const user = preloadedState.user;

  if (!user) {
    return null;
  }

  return (
    <>
      {/* A form post rather than fetch, so the browser follows the redirect to
          sign-in. It sits outside the menu, whose content is portalled out of
          any enclosing form. */}
      <form ref={signOutFormRef} method="post" action="/logout" hidden>
        <input type="hidden" name="csrf_token" value={preloadedState.csrfToken} />
      </form>

      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              variant="outline"
              size="icon-sm"
              className="tw:rounded-full"
              aria-label="Account menu"
            />
          }
        >
          <Avatar>
            <AvatarFallback>{user.name.charAt(0).toUpperCase()}</AvatarFallback>
          </Avatar>
        </DropdownMenuTrigger>
        <DropdownMenuContent
          align="end"
          className="tw:w-auto tw:max-w-[min(24rem,calc(100vw-2rem))] tw:min-w-72"
        >
          <DropdownMenuGroup>
            <DropdownMenuLabel className="tw:whitespace-normal">
              <div className="tw:flex tw:min-w-0 tw:flex-col">
                <span className="tw:truncate tw:text-sm tw:font-semibold tw:text-foreground">
                  {user.name}
                </span>
                <span className="tw:text-sm tw:text-muted-foreground">{user.role}</span>
                {/* `-mx-3` cancels the label's padding so the card's edges line
                    up with the menu items'. */}
                <div className="tw:-mx-3 tw:mt-2 tw:flex tw:min-w-0 tw:flex-col tw:rounded-[var(--radius-card)] tw:bg-muted tw:px-3 tw:py-2">
                  {user.school && (
                    <TruncatedText
                      text={user.school}
                      className="tw:font-semibold tw:text-foreground"
                    />
                  )}
                  <TruncatedText text={user.email} />
                </div>
              </div>
            </DropdownMenuLabel>
          </DropdownMenuGroup>
          <DropdownMenuSeparator className="tw:mt-2 tw:mb-3" />
          <DropdownMenuItem
            className="tw:py-2 tw:max-sm:py-3"
            onClick={() => signOutFormRef.current?.requestSubmit()}
          >
            <LogOutIcon />
            Sign out
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  );
}
