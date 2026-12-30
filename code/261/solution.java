class Solver {
    public static void main(String[] args) {
        long limit = 10000000000L;
        // Equal indices give exactly k = 2*m*(m+1).
        long last = ((long) Math.sqrt(2 * limit + 1) - 1) / 2;
        long sum = 2 * last * (last + 1) * (last + 2) / 3;
        var pivots = new java.util.HashSet<Long>();
        for (long base = 1; base * (4 * base + 3) * (4 * base + 3) <= 3 * limit; ++base) {
            // a[j] = (x_j - 1) / 2 for successive powers of a Pell solution.
            long[] a = new long[32];
            a[1] = base;
            a[2] = 4 * base * (base + 1);
            for (int s = 3; ; ++s) {
                a[s] = (4 * base + 2) * a[s - 1] - a[s - 2] + 2 * base;
                if (a[s] > 3 * limit) break;
                for (int i = 1; 2 * i < s; ++i) {
                    long k = (a[s] + a[i] - a[s - i]) / 2;
                    if (k <= limit) pivots.add(k);
                }
            }
        }
        // Exclude pivots already counted by the equal-index formula.
        for (long k : pivots) {
            long r = (long) Math.sqrt(2 * k + 1);
            if (r * r != 2 * k + 1) sum += k;
        }
        System.out.println(sum);
    }
}
