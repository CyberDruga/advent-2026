#!/usr/bin/env nu

def main [] {}

def sorted-list [] {
  open input.txt 
    | lines
    | uniq -c
    | sort-by count --reverse
    | get value
    | each { into int }
}

def "main part-two" [] {
  sorted-list 
    | last 3
    | reduce {|a,b| $a * $b}
}

def "main part-one" [] {
  sorted-list 
    | first 3
    | reduce {|a,b| $a * $b}
}

