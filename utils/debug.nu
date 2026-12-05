

export def main [ msg: string ] {
  if $env.DEBUG? == "true" {
    print -e $"(ansi red)DEBUG: ($msg)(ansi reset)"
  }
}

