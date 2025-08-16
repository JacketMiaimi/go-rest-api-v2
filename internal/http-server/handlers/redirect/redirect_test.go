// Проверяет перенапрвление на нужного URL 

package redirect_test

import (
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.mod/internal/http-server/handlers/redirect"
	mock_redirect "go.mod/internal/http-server/handlers/redirect/mock"
	"go.mod/internal/lib/api"
	slogDiscard "go.mod/internal/lib/logger/handlers/slogdiscard"
	"go.uber.org/mock/gomock"
	"gopkg.in/go-playground/assert.v1"
)

func TestRedirectHandler(t *testing.T) {
	cases := []struct{
		name      string
		alias 	  string
		url   	  string
		respError string
		mockError error
	}{
		{
			name: "allGood",
			alias:"google",
			url: "https://www.google.com/",
		},
	}

	for _, tc := range cases{
		t.Run(tc.name, func(t *testing.T) {
			// создаем контролер мока 
			c := gomock.NewController(t)
			defer c.Finish()

			// Создаем мок
			URLRedirectMock := mock_redirect.NewMockURLGetter(c)
			
			if tc.respError == "" || tc.mockError != nil{
				URLRedirectMock.EXPECT().GetURL(tc.alias).Return(tc.url, tc.mockError).Times(1)
			}

			r := chi.NewRouter()
			r.Get("/{alias}", redirect.New(slogDiscard.NewDiscardLogger(), URLRedirectMock))

			ts := httptest.NewServer(r)
			defer ts.Close()

			redirectedToURL, err := api.GetRedirect(ts.URL + "/" + tc.alias)
			require.NoError(t, err)

			// Check the final URL after redirection.
			assert.Equal(t, tc.url, redirectedToURL)
		
		})
	}
}