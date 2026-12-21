class Solver {
    static long steps(long x, long y) {
        long count = 0;
        while (y > 0) {
            count += x / y;
            long rem = x % y;
            x = y;
            y = rem;
        }
        return count;
    }

    static long divisor(int i, int j, int l, long cap) {
        long d = 1;
        while (i-- > 0) d *= 2;
        while (j-- > 0 && d <= cap) d *= 3;
        while (l-- > 0 && d <= cap) d *= 5;
        return d;
    }

    static long solve() {
        long a = 1, b = 1, sum = 0;
        for (int k = 1; k <= 18; ++k) {
            a *= 6;
            b *= 10;
            for (int i = 0; i <= 2*k; ++i) {
                for (int j = 0; j <= k; ++j) {
                    for (int l = 0; l <= k; ++l) {
                        long d = divisor(i, j, l, b);
                        if (d > b) break;
                        if (d > divisor(2*k-i, k-j, k-l, b)) continue;
                        long t = Math.min(steps(a, d), steps(b, d));
                        sum += t;
                        if (d > a) sum += t - 1;
                    }
                }
            }
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
