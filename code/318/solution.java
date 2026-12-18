class Solver {
    static long solve(int limit) {
        double threshold = limit * Math.log(10.0);
        long total = 0;
        for (int p = 1; 2 * p < limit; ++p) {
            for (int k = 1; 2 * p + k <= limit && (k - 1) * (k - 1) < 4 * p; ++k) {
                int q = p + k;
                // Rationalize 1 - (Math.sqrt(q) - Math.sqrt(p))^2 near the boundary.
                double gap = (4 * p - (k - 1) * (k - 1)) / (2 * Math.sqrt(p * q) + p + q - 1);
                total += (long) Math.ceil(threshold / -Math.log1p(-gap));
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2011));
    }
}
