import java.util.ArrayList;
import java.util.Arrays;

class Solver {
    static final int MOD = 100000007;
    static final int STATES = 512;

    static void fillLayer(int mask, int above, ArrayList<Integer> edges) {
        if (mask == STATES - 1) {
            edges.add(above);
            return;
        }
        int bit = (mask + 1) & ~mask;
        fillLayer(mask | bit, above | bit, edges);
        if ((bit & 0b100100100) == 0 && (mask & (bit << 1)) == 0)
            fillLayer(mask | bit | (bit << 1), above, edges);
        if (bit < 64 && (mask & (bit << 3)) == 0)
            fillLayer(mask | bit | (bit << 3), above, edges);
    }

    static long[] initial() {
        ArrayList<ArrayList<Integer>> edges = new ArrayList<>();
        for (int i = 0; i < STATES; ++i) edges.add(new ArrayList<>());
        for (int i = 0; i < STATES; ++i) fillLayer(i, 0, edges.get(i));
        long[] ways = new long[STATES];
        long[] terms = new long[2 * STATES];
        ways[0] = 1;
        for (int t = 0; t < 2 * STATES; ++t) {
            terms[t] = ways[0];
            for (int step = 0; step < 2; ++step) {
                long[] next = new long[STATES];
                for (int i = 0; i < STATES; ++i) {
                    if (ways[i] == 0) continue;
                    for (int j : edges.get(i)) next[j] += ways[i];
                }
                for (int i = 0; i < STATES; ++i) ways[i] = next[i] % MOD;
            }
        }
        return terms;
    }

    static long inverse(long a) {
        long value = 1;
        for (int n = MOD - 2; n > 0; n /= 2) {
            if (n % 2 == 1) value = value * a % MOD;
            a = a * a % MOD;
        }
        return value;
    }

    // Berlekamp-Massey over the prime field.
    static long[] recurrence(long[] terms) {
        long[] c = new long[2 * STATES + 1];
        long[] old = new long[2 * STATES + 1];
        c[0] = old[0] = 1;
        int order = 0, shift = 1, previous = 0;
        long last = 1;
        for (int i = 0; i < 2 * STATES; ++i) {
            long error = terms[i];
            for (int j = 1; j <= order; ++j) error = (error + c[j] * terms[i - j]) % MOD;
            if (error != 0) {
                long[] saved = c.clone();
                long factor = error * inverse(last) % MOD;
                for (int j = 0; j <= previous; ++j) {
                    c[j + shift] = (c[j + shift] + MOD - factor * old[j] % MOD) % MOD;
                }
                if (2 * order <= i) {
                    previous = order;
                    order = i + 1 - order;
                    old = saved;
                    last = error;
                    shift = 0;
                }
            }
            ++shift;
        }
        long[] coeff = new long[order];
        for (int i = 0; i < order; ++i) coeff[i] = (MOD - c[i + 1]) % MOD;
        return coeff;
    }

    static long[] multiply(long[] a, long[] b, long[] coeff) {
        int d = coeff.length;
        long[] c = new long[2 * d - 1];
        for (int i = 0; i < d; ++i)
            for (int j = 0; j < d; ++j) c[i + j] += a[i] * b[j];
        for (int i = 2 * d - 2; i >= d; --i) {
            long x = c[i] % MOD;
            for (int j = 0; j < d; ++j) c[i - 1 - j] += x * coeff[j];
        }
        c = Arrays.copyOf(c, d);
        for (int i = 0; i < d; ++i) c[i] %= MOD;
        return c;
    }

    static long solve(int exponent) {
        long[] terms = initial();
        long[] coeff = recurrence(terms);
        // Index in the even-height sequence is 5 * 10^(exponent-1).
        long[] poly = new long[coeff.length];
        poly[5] = 1;
        for (int i = 1; i < exponent; ++i) {
            long[] square = multiply(poly, poly, coeff);
            long[] fourth = multiply(square, square, coeff);
            long[] eighth = multiply(fourth, fourth, coeff);
            poly = multiply(eighth, square, coeff);
        }
        long result = 0;
        for (int i = 0; i < coeff.length; ++i) result += poly[i] * terms[i];
        return result % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
