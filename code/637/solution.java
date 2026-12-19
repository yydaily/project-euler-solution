class Solver {
    static int search(int x, int offset, int base, int[] steps) {
        int best = 1+steps[x+offset];
        for (int p = base; p <= x && best > 2; p *= base) {
            int v = search(x/p, offset+x%p, base, steps);
            if (v < best) best = v;
        }
        return best;
    }

    static int[] distances(int n, int base) {
        int size = n < 63 ? 64 : n+1;
        int[] digits = new int[size], steps = new int[n+1];
        long accept = 0;
        for (int i = 1; i < size; ++i) {
            digits[i] = digits[i/base]+i%base;
            if (i < 63 && digits[i] < base) accept |= 1L << i;
        }
        long[] masks = new long[n/base+1];
        for (int x = 1; x <= n; ++x) {
            long bits = 0;
            for (int p = base; p <= x; p *= base) {
                int tail = x%p;
                if (tail >= 63) break;
                bits |= masks[x/p] << tail;
            }
            if (x <= n/base) masks[x] = bits | (x < 63 ? 1L << x : 0);
            if (x < base) continue;
            if (digits[x] < base) steps[x] = 1;
            else if ((bits & accept) != 0) steps[x] = 2;
            else {
                // Check all remaining cuts when the small sums are inconclusive.
                int best = 1+steps[digits[x]];
                for (int p = base; p <= x && best > 2; p *= base) {
                    int v = search(x/p, x%p, base, steps);
                    if (v < best) best = v;
                }
                steps[x] = best;
            }
        }
        return steps;
    }

    static long solve(int n) {
        int[] a = distances(n, 10);
        int[] b = distances(n, 3);
        long total = 0;
        for (int i = 1; i <= n; ++i) if (a[i] == b[i]) total += i;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
