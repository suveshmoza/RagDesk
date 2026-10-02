import { useMediaQuery } from '@/hooks/use-media-query';

const MOBILE_QUERY = '(max-width: 899px)';

export function useIsMobile() {
  return useMediaQuery(MOBILE_QUERY);
}
