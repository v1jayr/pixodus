Pod::Spec.new do |s|
  s.name           = 'PixodusPhotos'
  s.version        = '0.1.0'
  s.summary        = 'Photo library access, hashing and analysis for Pixodus'
  s.description    = 'Reads the iOS photo library with PhotoKit for the Pixodus app.'
  s.author         = ''
  s.homepage       = 'https://docs.expo.dev/modules/'
  s.platforms      = { :ios => '16.4' }
  s.source         = { git: '' }
  s.static_framework = true

  s.dependency 'ExpoModulesCore'
  s.frameworks = 'Photos'

  # Swift/Objective-C compatibility
  s.pod_target_xcconfig = {
    'DEFINES_MODULE' => 'YES',
  }

  s.source_files = "**/*.{h,m,mm,swift,hpp,cpp}"
end
