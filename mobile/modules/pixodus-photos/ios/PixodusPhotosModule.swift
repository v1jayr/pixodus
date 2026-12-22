import ExpoModulesCore
import Photos

public class PixodusPhotosModule: Module {
  public func definition() -> ModuleDefinition {
    Name("PixodusPhotos")

    // Current photo library permission, without prompting the user.
    Function("getAuthorizationStatus") { () -> String in
      switch PHPhotoLibrary.authorizationStatus(for: .readWrite) {
      case .notDetermined: return "notDetermined"
      case .restricted: return "restricted"
      case .denied: return "denied"
      case .authorized: return "authorized"
      case .limited: return "limited"
      @unknown default: return "unknown"
      }
    }
  }
}
