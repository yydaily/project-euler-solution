class Solver {
    static double correction(double x) {
        double y = 1/x, z = y*y;
        return y/2-z/12+z*z/120-z*z*z/252;
    }

    static double harmonic(long n) {
        int m = n < 128 ? (int)n : 128;
        double total = 0;
        for (int i = 1; i <= m; i++) total += 1.0/i;
        return total+Math.log((double)n/m)+correction(n)-correction(m);
    }

    static double difference(long n) {
        int depth = 0;
        for (long x = n; x > 0; x >>= 1) ++depth;
        double balanced = (depth*(n+1)-(1L << depth)+1)/(double)n;
        double randomised = 2*(n+1)*harmonic(n)/n-3;
        return randomised-balanced;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", difference(10000000000L));
    }
}
