import java.util.ArrayList;

class Solver {
    static long noCarry(long limit, long n, int base) {
        long count = 0, ways = 1;
        while (limit > 0) {
            long digit = limit % base, choices = base - n % base;
            count = Math.min(digit, choices) * ways + (digit < choices ? count : 0);
            ways *= choices;
            limit /= base;
            n /= base;
        }
        return count;
    }

    static ArrayList<Long> residues(long n, int base, int digits) {
        ArrayList<Long> values = new ArrayList<>();
        values.add(0L);
        long place = 1;
        for (int i = 0; i < digits; ++i) {
            int size = values.size();
            for (int d = 1; d < base - n % base; ++d) {
                for (int j = 0; j < size; ++j) values.add(values.get(j) + d * place);
            }
            n /= base;
            place *= base;
        }
        return values;
    }

    static boolean compatible(long a, long b) {
        while (b > 0) {
            if (a % 5 + b % 5 >= 5) return false;
            a /= 5;
            b /= 5;
        }
        return true;
    }

    static long solve(int digits, long n) {
        long two = 1, five = 1;
        for (int i = 0; i < digits; ++i) {
            two *= 2;
            five *= 5;
        }
        long limit = two * five - n;
        long inv = 1;
        while (inv * five % two != 1) inv += 2;
        ArrayList<Long> binary = residues(n, 2, digits);
        long both = 0;
        for (long a : residues(n, 5, digits)) {
            for (long b : binary) {
                // CRT gives exactly one candidate below 10^digits.
                long t = (b - a % two + two) * inv % two;
                long x = a + five * t;
                if (x < limit && (x & n) == 0 && compatible(t, n / five)) ++both;
            }
        }
        return limit - noCarry(limit, n, 2) - noCarry(limit, n, 5) + both;
    }

    public static void main(String[] args) {
        System.out.println(solve(18, 1000000000000L - 10));
    }
}
