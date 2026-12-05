package wizard

import (
	"fmt"
	"io"
	"os"
)

// chameleonArt: camaleón ASCII de "pils" (ascii.co.uk/art/chameleon).
// Solo ASCII imprimible, ancho <= 47 columnas: se renderiza bien en cualquier
// CMD/PowerShell sin cambiar la página de códigos. Se conserva la firma.
const chameleonArt = `                      _       _._
               _,,-''' ''-,_ }'._''.,_.=._
            ,-'      _ _    '        (  @)'-,
          ,'  _..==;;::_::'-     __..----'''}
         :  .'::_;==''       ,'',: : : '' '}
        }  '::-'            /   },: : : :_,'
       :  :'     _..,,_    '., '._-,,,--\'    _
      :  ;   .-'       :      '-, ';,__\.\_.-'
     {   '  :    _,,,   :__,,--::',,}___}^}_.-'
     }        _,'__''',  ;_.-''_.-'
    :      ,':-''  ';, ;  ;_..-'
_.-' }    ,',' ,''',  : ^^
_.-''{    { ; ; ,', '  :
      }   } :  ;_,' ;  }
       {   ',',___,'   '
        ',           ,'
          '-,,__,,-'
`

// wordmarkArt: "CHAMELEON" en estilo FIGlet standard (66 columnas, ASCII puro).
const wordmarkArt = `  ____  _   _     _     __  __  _____  _      _____   ___   _   _
 / ___|| | | |   / \   |  \/  || ____|| |    | ____| / _ \ | \ | |
| |    | |_| |  / _ \  | |\/| ||  _|  | |    |  _|  | | | ||  \| |
| |___ |  _  | / ___ \ | |  | || |___ | |___ | |___ | |_| || |\  |
 \____||_| |_|/_/   \_\|_|  |_||_____||_____||_____| \___/ |_| \_|
`

const tagline = "Chameleon — Asistente de Auditoría Ofensiva"

// PrintLogo: dibujo + wordmark + subtítulo, TODO en verde si la consola lo
// soporta; en buffers/tests o consolas sin ANSI queda en texto plano (fail-safe).
func PrintLogo(out io.Writer) {
	art := chameleonArt + "\n" + wordmarkArt + "\n" + tagline + "\n\n"
	if f, ok := out.(*os.File); ok && isTTY(f) && enableANSI(f) {
		fmt.Fprint(out, "\x1b[92m"+art+"\x1b[0m")
		return
	}
	fmt.Fprint(out, art)
}
