import java.util.Locale;
class Solver {
    static final double[] memo = new double[5*14*14*14*14];

    static double expected(int[] counts, int last) {
        int key = last, left = 0;
        for (int r = 1; r <= 4; ++r) {
            key = 14*key+counts[r];
            left += r*counts[r];
        }
        if (left == 0) return 0;
        if (memo[key] > 0) return memo[key];
        double value = 1;
        for (int r = 1; r <= 4; ++r) {
            int ways = r*(counts[r] - (last == r ? 1 : 0));
            if (ways == 0) continue;
            --counts[r];
            ++counts[r-1];
            value += ways*expected(counts,r-1)/left;
            --counts[r-1];
            ++counts[r];
        }
        memo[key] = value;
        return value;
    }

    static String solve() {
        return String.format(Locale.ROOT, "%.8f", expected(new int[]{0,0,0,0,13},0));
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
