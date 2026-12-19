class Solver {
    static final long MOD = 1000000007;

    // Length, power of ten, value, sum of powers, prefixes, suffixes, substrings.

    static long[] concat(long[] a, long[] b) {
        return new long[] {
            (a[0]+b[0])%MOD, a[1]*b[1]%MOD, (a[2]*b[1]+b[2])%MOD,
            (a[3]+a[1]*b[3])%MOD, (a[4]+b[4]+a[2]*b[3])%MOD,
            (a[5]*b[1]+a[0]*b[2]+b[5])%MOD,
            (a[6]+b[6]+a[5]*b[3]+a[0]*b[4])%MOD
        };
    }

    static long[] primeBlock(int n) {
        int limit = 16*n + 100;
        boolean[] composite = new boolean[limit];
        for (int p = 2; p*p < limit; ++p)
            if (!composite[p])
                for (int j = p*p; j < limit; j += p) composite[j] = true;
        long length = 0, power = 1, value = 0, geom = 0, pre = 0, suf = 0, total = 0;
        for (int p = 2; p < limit; ++p) {
            if (composite[p]) continue;
            for (char c : Integer.toString(p).toCharArray()) {
                int d = c-'0';
                ++length;
                power = power*10%MOD;
                value = (10*value+d)%MOD;
                geom = (geom+power)%MOD;
                pre = (pre+value)%MOD;
                suf = (10*suf+length*d)%MOD;
                total = (total+suf)%MOD;
            }
            if (--n == 0) return new long[] {length, power, value, geom, pre, suf, total};
        }
        throw new IllegalArgumentException("prime bound");
    }

    static long solve(int n, long k) {
        long[] block = primeBlock(n);
        long[] result = {0, 1, 0, 0, 0, 0, 0};
        while (k > 0) {
            if ((k & 1) != 0) result = concat(result, block);
            block = concat(block, block);
            k >>= 1;
        }
        return result[6];
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 1000000000000L));
    }
}
