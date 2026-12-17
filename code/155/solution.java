import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

class Solver {
    static final int LIMIT = 18;

    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    // Each component for n capacitors is at most 2^(n-1).
    static long key(int p, int q) {
        return ((long) p << LIMIT) | q;
    }

    public static void main(String[] args) {
        List<List<int[]>> layers = new ArrayList<>();
        for (int n = 0; n <= LIMIT; ++n) layers.add(new ArrayList<>());
        layers.get(1).add(new int[]{1, 1});
        Set<Long> seen = new HashSet<>();
        seen.add(key(1, 1));
        for (int n = 2; n <= LIMIT; ++n) {
            for (int i = 1; i <= n / 2; ++i) {
                for (int[] x : layers.get(i)) {
                    for (int[] y : layers.get(n - i)) {
                        int p = x[0] * y[1] + x[1] * y[0], q = x[1] * y[1];
                        int factor = gcd(p, q);
                        int a = Math.min(p, q) / factor, b = Math.max(p, q) / factor;
                        if (seen.add(key(a, b)) && n < LIMIT) {
                            layers.get(n).add(new int[]{a, b});
                            layers.get(n).add(new int[]{b, a});
                        }
                    }
                }
            }
        }
        // Only unit capacitance is its own reciprocal.
        System.out.println(2 * seen.size() - 1);
    }
}
