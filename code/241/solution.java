class Solver {
    static final long LIMIT = 1_000_000_000_000_000_000L;
    static final long[] SMALL = {3, 5, 7, 11, 13, 17, 19, 23};

    static long gcd(long a, long b) {
        while (b != 0) {
            long next = a % b;
            a = b;
            b = next;
        }
        return a;
    }

    static long search(long n, long sigma, long target, long minimum) {
        // The remaining coprime factor must have quotient target*n/(2*sigma).
        long numerator = target * (n / 2);
        if (numerator <= sigma) return numerator == sigma ? n : 0;
        long den = sigma / gcd(numerator, sigma);
        if (den > LIMIT / n || gcd(den, n) != 1) return 0;

        long[] candidates;
        if (den > 1) {
            long p = 3;
            while (p * p <= den && den % p != 0) p += 2;
            candidates = new long[]{p * p <= den ? p : den};
        } else {
            // An integer quotient >= 2 requires a prime below 29.
            candidates = SMALL;
        }
        long total = 0;
        for (long p : candidates) {
            if (p < minimum || n % p == 0) continue;
            long lower = den == 1 ? p + 1 : minimum;
            long power = 1, divisorSum = 1;
            while (power <= LIMIT / n / p) {
                power *= p;
                divisorSum += power;
                total += search(n * power, sigma * divisorSum, target, lower);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        long total = 0;
        for (int t = 3; t <= 13; t += 2) {
            for (long n = 2; n <= LIMIT; n *= 2) total += search(n, 2 * n - 1, t, 3);
        }
        System.out.println(total);
    }
}
