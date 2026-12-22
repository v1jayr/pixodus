import { NativeModule, requireNativeModule } from 'expo';

import type { AuthorizationStatus } from './PixodusPhotos.types';

declare class PixodusPhotosModule extends NativeModule {
  getAuthorizationStatus(): AuthorizationStatus;
}

export default requireNativeModule<PixodusPhotosModule>('PixodusPhotos');
