struct Day01;

impl aoc::Day for Day01 {
    const DAY: u32 = 1;
    type Output = usize;

    fn part1(input: &str) -> usize {
        let _ = input;
        0
    }

    fn part2(input: &str) -> usize {
        let _ = input;
        0
    }
}

fn main() {
    aoc::run!(Day01);
}

#[cfg(test)]
mod tests {
    use super::*;
    use aoc::Day;
    use indoc::indoc;

    const EXAMPLE: &str = indoc! {"
        paste the example here
    "};

    #[test]
    fn p1() {
        assert_eq!(Day01::part1(EXAMPLE), 0);
    }

    #[test]
    fn p2() {
        assert_eq!(Day01::part2(EXAMPLE), 0);
    }
}
