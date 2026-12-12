package service

import "testing"

func TestParseLoadedPHPModules(t *testing.T) {
	raw := "[PHP Modules]\r\nbcmath\r\nCore\r\nfileinfo\r\n  igbinary  \r\nSwow\r\n\r\n[Zend Modules]\r\nZend OPcache\r\nthe ionCube PHP Loader\r\n"
	loaded := parseLoadedPHPModules(raw)

	for _, name := range []string{"bcmath", "core", "fileinfo", "igbinary", "swow", "zend opcache", "the ioncube php loader"} {
		if _, ok := loaded[name]; !ok {
			t.Fatalf("expected loaded module %q to be parsed", name)
		}
	}
	if _, ok := loaded["[php modules]"]; ok {
		t.Fatal("section header should not be treated as a module")
	}
}

func TestParseINIPHPModulesAndIsPHPModuleInstalled(t *testing.T) {
	ini := `
;extension=exif
#extension=zip
[PHP]
extension=fileinfo
extension = "redis.so" ; comment
extension=/opt/ace/server/php/85/lib/php/extensions/no-debug-non-zts-20250925/imagick.so
zend_extension=opcache.so
zend_extension=/usr/local/ioncube/ioncube_loader_lin_85.so
`
	configured := parseINIPHPModules(ini)
	loaded := parseLoadedPHPModules("[PHP Modules]\nSwow\n[Zend Modules]\nthe ionCube PHP Loader\n")

	cases := []struct {
		slug string
		want bool
	}{
		{slug: "fileinfo", want: true},
		{slug: "redis", want: true},
		{slug: "imagick", want: true},
		{slug: "Zend OPcache", want: true},
		{slug: "ionCube Loader", want: true},
		{slug: "Swow", want: true},
		{slug: "exif", want: false},
		{slug: "zip", want: false},
		{slug: "igbinary", want: false},
	}

	for _, tc := range cases {
		if got := isPHPModuleInstalled(tc.slug, loaded, configured); got != tc.want {
			t.Errorf("isPHPModuleInstalled(%q) = %v, want %v", tc.slug, got, tc.want)
		}
	}
}
