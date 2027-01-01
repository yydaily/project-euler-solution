import java.util.Locale;
class Solver {
    static String solve(int n) {
        boolean[] composite = new boolean[n+1];
        for (int p = 2; p*p <= n; ++p)
            if (!composite[p])
                for (int j = p*p; j <= n; j += p) composite[j] = true;

        double fixed = 0;
        for (int p = 3; p <= n; p += 10)
            if (!composite[p]) fixed += Math.log(p);

        int lower = 1;
        while (lower <= n/lower/lower) ++lower;
        int blocks = (n/lower+1)/10;
        double[] nine = new double[blocks+1];
        for (int i = 1; i <= blocks; ++i) {
            int q = 10*i-1;
            nine[i] = nine[i-1];
            if (!composite[q]) nine[i] += Math.log(q);
        }
        double prefix = 0, best = n;
        for (int p = 7; p <= n; p += 10) {
            if (composite[p]) continue;
            // Try p as the smallest omitted prime ending in 7.
            if (p >= lower) best = Math.min(best, prefix + nine[(n/p+1)/10]);
            if (prefix >= best) break;
            prefix += Math.log(p);
        }
        return String.format(Locale.ROOT, "%.6f", fixed + Math.min(prefix, best));
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
