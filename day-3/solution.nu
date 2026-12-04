#!/usr/bin/env nu

def main [] {}


def debug [ msg: string ] {
  if $env.DEBUG? == "true" {
    print -e $"(ansi red)DEBUG: ($msg)(ansi reset)"
  }
}

def get-map-matrix [ input = "input.txt" ] {
  open $input 
    | lines
    | each { split chars }
}
alias "main get-map-matrix" = get-map-matrix



def square-count [
  map
  line
  col
] {

  
}


def "main part-one" [ 
  input = "input.txt"
  --debug
] {

  if $debug {
    $env.DEBUG = "true"
  }

  let map = get-map-matrix $input
  
  mut square_count = 0

  for line in 0..(($map | length) - 2) {
    $env.lastTree = -1
    for col in 0..(($map | get $line | length) - 2) {

      debug $"line: ($line), col: ($col)"

      $square_count += if ($map | get $line | get $col) == "#" {

        let max_length = ($map | length) - $line

        debug $"max_length: ($max_length)"

        mut count = 0

        debug $"starting from position ($line):($col)"

        let line_list = ($col + 1)..(($map | get $line | length) - 1) 

        debug $"doing list from ($col + 1) to (($map | get $line | length) - 1 )"

        debug $"list: ($line_list)"

        for offset in 1..$max_length { 

          debug $"offset: ($offset)"

          let corners = {
            'tl':$"($line):($col)"
            'tr':$"($line):($col + $offset)"
            'bl':$"($line + $offset):($col)"
            'br':$"($line + $offset):($col + $offset)"
          }

          debug $"Checking ($corners)"

          $count += if (
                ($map | get -o $line | get -o ($col + $offset)) == "#" 
            and ($map | get -o ($line + $offset) | get -o $col) == "#" 
            and ($map | get -o ($line + $offset) | get -o ($col + $offset)) == "#" 
          ) {
            debug $"(ansi yellow)Found on ($corners)"
            1 
          } else { 0 }
        } 

        $count
      } else { 0 }

    }
  }

  $"Square found:\n($square_count)"

}

def is-any-negative [ list: list<int> ] {
  for item in $list {
    if $item < 0 { return true }
  }
  return false
}

def "main part-two" [ 
  input = "input.txt"
  --debug
] {

  if $debug {
    $env.DEBUG = "true"
  }

  let map = get-map-matrix $input
  
  mut square_count = 0

  for line in 0..(($map | length) - 2) {
    $env.lastTree = -1
    for col in 0..(($map | get $line | length) - 2) {

      debug $"line: ($line), col: ($col)"

      $square_count += if ($map | get $line | get $col) == "#" {

        let max_length = ($map | length) - $line

        debug $"max_length: ($max_length)"

        mut count = 0

        debug $"starting from position ($line):($col)"

        let line_list = ($col + 1)..(($map | get $line | length) - 1) 

        debug $"doing list from ($col + 1) to (($map | get $line | length) - 1 )"

        debug $"list: ($line_list)"

        for offset in 1..$max_length { 


          for deviation in 0..$max_length {
            debug $"offset: ($offset), deviation: ($deviation)"

            let corners = {
              'tl':{ line: ($line ) col: ($col) }
              'tr':{ line: ($line + $deviation ) col: ($col + $offset) }
              'bl':{ line: ($line + $offset ) col: ($col - $deviation) }
              'br':{ line: ($line + $offset + $deviation ) col: ($col + $offset - $deviation) }
            }

            debug $"Checking ($corners)"

            if (is-any-negative ($corners | flatten | rotate | get column0)) {
              debug "One or more target is negative. Skipping."
              continue 
            }

            $count += if (
                  ($map | get -o ($corners | get tr.line) | get -o ($corners | get tr.col)) == "#" 
              and ($map | get -o ($corners | get bl.line) | get -o ($corners | get bl.col)) == "#" 
              and ($map | get -o ($corners | get br.line) | get -o ($corners | get br.col)) == "#" 
            ) {
              debug $"(ansi yellow)Found on ($corners)"
              1 
            } else { 0 }
          }
        } 

        $count
      } else { 0 }

    }
  }

  $"Square found:\n($square_count)"

}


