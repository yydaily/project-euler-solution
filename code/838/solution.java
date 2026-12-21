import java.util.Locale;
class Solver {
    static String solve(int n) {
        boolean[] composite = new boolean[n+1];
        for (int p = 2; p*p <= n; ++p)
            if (!composite[p])
                for (int j = p*p; j <= n; j += p) composite[j] = true;

        double[] nine = new double[n+1];
        double fixed = 0;
        for (int p = 2; p <= n; ++p) {
            nine[p] = nine[p-1];
            if (composite[p]) continue;
            if (p%10 == 3) fixed += Math.log(p);
            if (p%10 == 9) nine[p] += Math.log(p);
        }
        double prefix = 0, best = n;
        for (int p = 7; p <= n; p += 10) {
            if (composite[p]) continue;
            // Try p as the smallest omitted prime ending in 7.
            if (p > n/p/p) best = Math.min(best, prefix + nine[n/p]);
            prefix += Math.log(p);
        }
        return String.format(Locale.ROOT, "%.6f", fixed + Math.min(prefix, best));
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
