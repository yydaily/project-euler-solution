import java.util.*;
class Solver {
    static String solve(int index) {
        long[] losing = new long[128];
        long a = 1, b = 1;
        for (int t = 2; t <= index; ++t) {
            losing[0] = 1;
            long num = 0, den = 1;
            int j = 0, first = 0;
            for (int i = 0; ; ++i) {
                long x = losing[i];
                if (x*b > a*losing[j]) ++j;
                else first = i;
                if (j > 0 && (num == 0 || x*den < num*losing[j-1])) {
                    num = x;
                    den = losing[j-1];
                }
                // Later candidate ratios are weighted averages of earlier ones.
                if (j > first) break;
                if (i+1 == losing.length) losing = Arrays.copyOf(losing, 2*losing.length);
                losing[i+1] = x+losing[j];
            }
            a = num;
            b = den;
        }
        return String.format(Locale.ROOT, "%.10f", (double)a/b);
    }

    public static void main(String[] args) {
        System.out.println(solve(123456));
    }
}
