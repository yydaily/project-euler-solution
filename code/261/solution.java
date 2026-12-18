class Solver {
    public static void main(String[] args) {
        long limit = 10000000000L;
        var pivots = new java.util.HashSet<Long>();
        for (long base = 1; 2 * base * (base + 1) <= limit; ++base) {
            // a[j] = (x_j - 1) / 2 for successive powers of a Pell solution.
            long[] a = new long[32];
            a[1] = base;
            for (int s = 2; ; ++s) {
                a[s] = (4 * base + 2) * a[s - 1] - a[s - 2] + 2 * base;
                if (a[s] > 3 * limit) break;
                for (int i = 1; i <= s / 2; ++i) {
                    long k = (a[s] + a[i] - a[s - i]) / 2;
                    if (k <= limit) pivots.add(k);
                }
            }
        }
        long sum = 0;
        for (long k : pivots) sum += k;
        System.out.println(sum);
    }
}
