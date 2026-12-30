class Solver {
    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        int[] one = new int[root+1], three = new int[root+1], active = new int[root];
        long[] high1 = new long[root+1], high3 = new long[root+1];
        for (int i = 1; i <= root; ++i) {
            active[i-1] = i;
            one[i] = (i-1)/4;
            three[i] = (i+1)/4;
            high1[i] = (n/i-1)/4;
            high3[i] = (n/i+1)/4;
        }
        // Final high denominators are squares or twice squares.
        int size = root;
        for (int p = 3; p <= root; p += 2) {
            long a = one[p-1], b = three[p-1], square = (long)p*p;
            if (one[p] == a && three[p] == b) continue;
            boolean flip = p%4 == 3;
            int keep = 0;
            long end = n/square;
            for (int t = 0; t < size; t++) {
                int i = active[t];
                if (i > end) break;
                boolean odd = false;
                for (int v = i; v%p == 0; v /= p) odd = !odd;
                if (odd) continue;
                active[keep++] = i;
                long j = (long)i*p;
                long u = (j <= root ? high1[(int)j] : one[(int)(n/j)]) - a;
                long v = (j <= root ? high3[(int)j] : three[(int)(n/j)]) - b;
                high1[i] -= flip ? v : u;
                high3[i] -= flip ? u : v;
            }
            size = keep;
            for (int i = root; i >= square; --i) {
                long u = one[i/p]-a, v = three[i/p]-b;
                one[i] -= flip ? v : u;
                three[i] -= flip ? u : v;
            }
        }

        byte[] parity = new byte[root+1];
        long total = 0;
        for (int p = 5; p <= root; p += 4) {
            if (one[p] == one[p-1]) continue;
            for (long power = p; power <= root; power *= p)
                for (int j = (int)power; j <= root; j += (int)power) parity[j] ^= 1;

            // Correct the contributions of odd exponents above one.
            int sign = -1;
            long square = (long)p*p;
            for (long power = square*p; power <= n; power *= square) {
                for (int scale = 1; scale <= 2; ++scale)
                    total += sign*(long)Math.sqrt(n/(scale*power));
                sign = -sign;
                if (power > n/square) break;
            }
        }
        for (int scale = 1; scale <= 2; ++scale) {
            for (long m = 1; scale*m*m <= n; ++m) {
                long j = scale*m*m;
                total += parity[(int)m];
                total += j <= root ? high1[(int)j] : one[(int)(n/j)];
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
