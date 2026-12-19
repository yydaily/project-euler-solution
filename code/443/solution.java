class Solver {
    // x is odd and at least 17.
    static long smallestFactor(long x) {
        if (x % 3 == 0) return 3;
        for (long p = 5; p * p <= x; p += 6) {
            if (x % p == 0) return p;
            if (x % (p + 2) == 0) return p + 2;
        }
        return x;
    }

    static long solve(long limit) {
        if (limit < 6) return limit + 9;
        if (limit < 9) return limit + 10;
        long n = 9;
        // At every jump g(n) = 3*n.
        while (n < limit) {
            long step = (smallestFactor(2 * n - 1) - 1) / 2;
            if (n + step > limit) break;
            n += step;
        }
        return limit + 2 * n;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
