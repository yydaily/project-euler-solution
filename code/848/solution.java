import java.util.Locale;
class Solver {
    static long ceilingBlock(long x) {
        long b = 3;
        while (b < x) b *= 2;
        return b;
    }

    static double probability(long m, long n) {
        if (m == 1) return 1;
        if (n == 1) return 1.0/m;
        if (m == 2) return 1-0.5/n;
        if (n == 2) return 1.5/m;
        long bound = ceilingBlock(n);
        double b = bound;
        if (m > bound) return b/m*(1-b/(3*n));
        double a = ceilingBlock(m);
        return 1-a/n*(3-a/m)/6;
    }

    static String solve() {
        double total = 0;
        long m = 1;
        for (int i = 0; i <= 20; ++i) {
            long n = 1;
            for (int j = 0; j <= 20; ++j) {
                total += probability(m,n);
                n *= 5;
            }
            m *= 7;
        }
        return String.format(Locale.ROOT, "%.8f", total);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
