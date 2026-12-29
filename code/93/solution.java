import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

class Solver {
    private record Fraction(int num, int den) {
        Fraction {
            int a = Math.abs(num), b = Math.abs(den);
            while (b != 0) {
                int remainder = a % b;
                a = b;
                b = remainder;
            }
            int divisor = den < 0 ? -a : a;
            num /= divisor;
            den /= divisor;
        }
    }

    // Intermediate results need exact fractions. Final results need only positive integers.
    private static void add(Set<Fraction> values, Set<Integer> targets, int num, int den) {
        if (targets == null)
            values.add(new Fraction(num, den));
        else if (num % den == 0 && num / den > 0)
            targets.add(num / den);
    }

    public static void main(String[] args) {
        List<Set<Fraction>> results = new ArrayList<>();
        for (int i = 0; i < (1 << 10); i++)
            results.add(new HashSet<>());
        for (int d = 0; d < 10; d++)
            results.get(1 << d).add(new Fraction(d, 1));

        int longest = 0, best = 0;
        for (int mask = 1; mask < (1 << 10); mask++) {
            int size = Integer.bitCount(mask);
            if (size < 2 || size > 4)
                continue;
            Set<Fraction> values = results.get(mask);
            Set<Integer> targets = size == 4 ? new HashSet<>() : null;
            // Split at the last operation, including the two-pair grouping.
            for (int left = (mask - 1) & mask; left != 0; left = (left - 1) & mask) {
                int right = mask ^ left;
                if (left > right)
                    continue;
                for (Fraction x : results.get(left)) {
                    for (Fraction y : results.get(right)) {
                        int a = x.num, b = x.den, c = y.num, d = y.den;
                        add(values, targets, a * d + b * c, b * d);
                        add(values, targets, a * c, b * d);
                        add(values, targets, a * d - b * c, b * d);
                        add(values, targets, b * c - a * d, b * d);
                        if (c != 0)
                            add(values, targets, a * d, b * c);
                        if (a != 0)
                            add(values, targets, b * c, a * d);
                    }
                }
            }
            if (size == 4) {
                int n = 0;
                while (targets.contains(n + 1))
                    n++;
                if (n > longest) {
                    longest = n;
                    best = mask;
                }
            }
        }
        for (int d = 0; d < 10; d++)
            if ((best & (1 << d)) != 0)
                System.out.print(d);
        System.out.println();
    }
}
