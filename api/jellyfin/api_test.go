/*
 * Jellycli is a terminal music player for Jellyfin.
 * Copyright (C) 2020 Tero Vierimaa
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package jellyfin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"tryffel.net/go/jellycli/config"
)

func TestNewJellyfinTrailingSlash(t *testing.T) {
	for _, prefix := range []string{"", "/jellyfin"} {
		t.Run(prefix+"/", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case prefix + "/System/Info/Public", prefix + "/System/Info":
					fmt.Fprint(w, "{}")
				default:
					t.Errorf("unexpected request path %q", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			_, err := NewJellyfin(&config.Jellyfin{
				Url:       server.URL + prefix + "/",
				Token:     "test",
				MusicView: "music",
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
