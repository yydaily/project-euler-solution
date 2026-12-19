class Solver {
    static final long MOD = 123454321;
    static final long INV = 96007682; // 999999 * INV = 1 modulo MOD

    static long series(long count) {
        long base = 1000000, power = 1;
        for (; count > 0; count >>= 1) {
            if ((count&1) != 0) power = power*base%MOD;
            base = base*base%MOD;
        }
        return (power-1+MOD)*INV%MOD;
    }

    static long solve(long n) {
        int[] digits = {1,2,3,4,3,2};
        int pos = 0;
        long total = 0;
        for (int i = 1; i <= 15 && i <= n; i++) {
            long first = 0, tail = 0;
            for (int left = i; left > 0; pos = (pos+1)%6) {
                first = first*10+digits[pos];
                left -= digits[pos];
            }
            // The next term in this class appends exactly six digits.
            for (int j = 0; j < 6; j++) tail = tail*10+digits[(pos+j)%6];
            long count = (n-i)/15+1, shift = tail*INV%MOD;
            total += (first+shift)*series(count)%MOD-(count%MOD)*shift%MOD;
        }
        return (total%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
