class Solver {
    static double solve(int n) {
        long a = 0, b = 1, u = 0, v = 1;
        for (int i = 2; i <= n; ++i) {
            long second = b+a, third = v+3*u;
            a = b;
            b = second;
            u = v;
            v = third;
        }
        double variance = b-1;
        return (v-3*b+2)/(variance*Math.sqrt(variance));
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(50));
    }
}
