class Solver {
    static long expected(long n) {
        long full = 1;
        int digits = 0;
        while (full <= n) {
            full *= 10;
            ++digits;
        }
        long total = full - digits + 1;
        for (long scale = 10; scale < full; scale *= 10) {
            if (n / (full / scale) == n % scale) total += scale;
        }
        return total;
    }

    static long solve(long top, int end) {
        long total = 0;
        for (int i = 2; i < end; ++i) total += expected(top / i);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L, 1000000));
    }
}
