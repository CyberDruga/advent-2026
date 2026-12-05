#!/usr/bin/env nu

use ../utils/debug.nu


def main [ ] {}


def "main part-one" [
  --debug 
  input = "input.txt" 
] {

}

 
def check-string [ string ] {

  let characters = $string | split chars | where $it != "?"

  mut pattern = characters

  let string_list = $string | split chars

  mut pattern_cursor = 0
  mut char_cursor = 0
  mut sure_position = 0 

  for _ in 0..100 { 
    let char = $characters | get $char_cursor

      let p_char = $pattern | get $pattern_cursor

      $pattern = if $char == $p_char {
        $pattern ++ [ $p_char ]
      } else if $char == "?" {
        $pattern ++ [ $p_char ]
      } else {
        $pattern
      }


  }

}
alias "main check-string" = check-string
