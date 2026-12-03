#!/usr/bin/env -S nu 



def main [] {}

alias "main next-tile" = next-tile
def next-tile [ current ] {
  match $current { 
    "r" => "o"
    "o" => "y"
    "y" => "g"
    "g" => "b"
    "b" => "v"
    "v" => "r"
    _   => {error make {msg: "Invalid input", labels: [{text: "Not a valid tile", span: (metadata $current).span}]}}
  }      
}

alias "main next-tile" = next-tile
def previou-tile [ current ] {
  match $current { 
    "r" => "v"
    "o" => "r"
    "y" => "o"
    "g" => "y"
    "b" => "g"
    "v" => "b"
    _   => {error make {msg: "Invalid input", labels: [{text: "Not a valid tile", span: (metadata $current).span}]}}
  }      
}

alias "main get-input" = get-input
def get-input [ file ] {
  open $file
    | split chars 
    | where $in != "\n"
}

def debug [ msg: string ] {
  if $env.DEBUG? == "true" {
    print -e $"(ansi red)DEBUG: ($msg)(ansi reset)"
  }
}

def "main part-one" [ 
  --debug             # enable debug messages
  input = "input.txt" # file to read inputs from 
] {
  if $debug {
    $env.DEBUG = "true"
  }
  
  mut walked = 0
  mut currentTile = "r"

  for wantedTile in (get-input $input) {
    mut continue = true
    while $continue {
      $currentTile = next-tile $currentTile
      $walked += 1

      $continue = not $currentTile == $wantedTile
    }
  }
  $"walked: \n($walked)"
}

def get-pool [ input = "input.txt" ] {
  get-input $input 
    | uniq -c 
    | transpose --header-row --as-record
}

alias "main get-pool" = get-pool 

def "main part-two" [ 
  --debug             # enable debug messages
  input = "input.txt" # file to read inputs from 
] {

  if $debug {
    $env.DEBUG = "true"
  }

  let order = {
    r: 0
    v: 1
    b: 2
    g: 3
    y: 4
    o: 5
  }

  let list = get-input $input | sort-by -c {| a , b | ($order | get $a) < ($order | get $b)  }

  debug $"rearanged to ($list)"
  
  mut walked = 0
  mut currentTile = "r"

  for wantedTile in ($list) {
    mut continue = true
    while $continue {
      $currentTile = next-tile $currentTile
      $walked += 1

      $continue = not $currentTile == $wantedTile
    }
  }
  $"walked: \n($walked)"
}
