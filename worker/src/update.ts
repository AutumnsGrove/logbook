// The update routes of the contract: nothing can be applied from inside this copy.
import { Refused } from './refused';
import { ok, type Route } from './router';

const noUpdating = async () => {
  throw new Refused(409, 'This copy updates itself. Every change is deployed for you.');
};

export const updateRoutes: Route[] = [
  // Nothing to update from inside: every merge to main is deployed (decision 64).
  ['GET', '/api/update', async () => ok({ hosted: true, installed: false, pending: false })],
  ['POST', '/api/update/check', noUpdating],
  ['POST', '/api/update/apply', noUpdating],
];
