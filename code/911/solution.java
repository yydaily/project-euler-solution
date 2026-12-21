class Solver {
    static double logMean(int n) {
        if (n == 0) return Math.log(192.0)/4;
        int t = 1;
        while (t <= n) t *= 2;
        double b = (double)(1L << n), q = (double)(1L << (t-n));
        double logProduct = Math.log(q) + 3*Math.log(q-1) + 3*Math.log(b-1);
        if (q == 2) return (logProduct + Math.log(2*(b-1))) / 10;
        return (logProduct + Math.log(b-1) + Math.log(q-2) - Math.log(q-1)) / 12;
    }

    static double solve() {
        double sum = 0;
        for (int n = 0; n <= 50; ++n) sum += logMean(n);
        return Math.exp(sum/51);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.6f%n", solve());
    }
}
