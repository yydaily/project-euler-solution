class Solver {
    static final long P = 2000000011;
    static final int LIMIT = 256;
    static int best = LIMIT+1, count = 0, length = 0;
    static java.util.HashMap<Long,int[]> small = new java.util.HashMap<>();
    static int[] primes = new int[LIMIT], path = new int[LIMIT], answer = new int[LIMIT];
    static long[] inv = new long[LIMIT];

    static long inverse(long x) {
        long y = 1;
        for (long e = P-2; e > 0; e /= 2) {
            if (e%2 == 1) y = y*x%P;
            x = x*x%P;
        }
        return y;
    }

    static void build() {
        long x = 1;
        for (int a = 0; a <= LIMIT; ++a, x = x*2%P) {
            long y = x;
            for (int b = 0; a+2*b <= LIMIT; ++b, y = y*3%P) {
                long z = y;
                for (int c = 0; a+2*b+4*c <= LIMIT; ++c, z = z*5%P) {
                    int cost = a+2*b+4*c;
                    if (!small.containsKey(z) || cost < small.get(z)[0])
                        small.put(z, new int[]{cost,a,b,c});
                }
            }
        }
    }

    static void search(int start, int cost, long need, int depth) {
        if (small.containsKey(need)) {
            int[] hit = small.get(need);
            if (cost+hit[0] < best) {
                best = cost+hit[0];
                length = 0;
                for (int i = 0; i < hit[1]; ++i) answer[length++] = 2;
                for (int i = 0; i < hit[2]; ++i) answer[length++] = 3;
                for (int i = 0; i < hit[3]; ++i) answer[length++] = 5;
                for (int i = 0; i < depth; ++i) answer[length++] = path[i];
            }
        }
        for (int i = start; i < count && cost+primes[i]-1 < best; ++i) {
            path[depth] = primes[i];
            search(i, cost+primes[i]-1, need*inv[i]%P, depth+1);
        }
    }

    static java.math.BigInteger solve() {
        build();
        for (int q = 7; q <= LIMIT+1; ++q) {
            int d = 2;
            while (d*d <= q && q%d != 0) ++d;
            if (d*d > q) {
                primes[count] = q;
                inv[count++] = inverse(q);
            }
        }
        search(0, 0, P-1, 0);
        java.util.HashSet<Long> used = new java.util.HashSet<>();
        long value = 1;
        java.math.BigInteger product = java.math.BigInteger.ONE;
        for (int i = 0; i < length; ++i) {
            long x = inverse(value);
            value = value*answer[i]%P;
            if (!used.add(x) || !used.add(value))
                throw new IllegalStateException("Repeated endpoint");

            product = product.multiply(java.math.BigInteger.valueOf(answer[i]));
        }
        if (value != P-1) throw new IllegalStateException("No certificate");
        return product;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
