import java.util.*;
class Solver {
    static String solve(int index) {
        long[] losing = new long[128];
        losing[0] = 1;
        // Strict prefix minima, stored as numerator and denominator indices.
        int[] rows = new int[128], cols = new int[128];
        int i = 0, j = 0, size = 0;
        long a = 1, b = 1;
        for (int t = 2; t <= index; ++t) {
            long num = 0, den = 1;
            if (size > 0) {
                num = losing[rows[size-1]];
                den = losing[cols[size-1]];
            }
            int first = i;
            for (;; ++i) {
                long x = losing[i];
                if (x*b > a*losing[j]) {
                    if (num == 0 || x*den < num*losing[j]) {
                        if (size == rows.length) {
                            rows = Arrays.copyOf(rows, 2*size);
                            cols = Arrays.copyOf(cols, 2*size);
                        }
                        rows[size] = i;
                        cols[size++] = j;
                        num = x;
                        den = losing[j];
                    }
                    if (++j > first) break;
                } else {
                    first = i;
                }
                if (i+1 == losing.length) losing = Arrays.copyOf(losing, 2*losing.length);
                losing[i+1] = x+losing[j];
            }
            // At equality the previous step size still suffices. Resume here.
            --size;
            i = rows[size];
            j = cols[size];
            a = num;
            b = den;
        }
        return String.format(Locale.ROOT, "%.10f", (double)a/b);
    }

    public static void main(String[] args) {
        System.out.println(solve(123456));
    }
}
