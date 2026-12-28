import type { Policy } from '@autumnsgrove/shell';

export const policy: Policy = {
  cachePrefix: 'logbook-shell-',
  // Always data, never cache.
  dataPaths: ['/api', '/healthz'],
};
