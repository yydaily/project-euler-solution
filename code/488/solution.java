class Solver {
    static final long MOD = 1000000000;

    static long solve(long n) {
        long total = 0;
        for (long h = 2; h <= n; h *= 2) {
            long m = Math.min(h,n-h+1);
            long pairs = m%2 == 0 ? m/2%MOD*((m-1)%MOD)%MOD
                                  : m%MOD*((m-1)/2%MOD)%MOD;
            total = (total+pairs*((2*h-3)%MOD)+pairs*((m-1)%MOD))%MOD;
            // Each bit contributes once per pair with different bits.
            for (long bit = 1; bit < m; bit *= 2) {
                long tail = m%(2*bit);
                long ones = m/(2*bit)*bit+(tail > bit ? tail-bit : 0);
                total = (total+bit%MOD*(ones%MOD)%MOD*((m-ones)%MOD))%MOD;
            }
            // Remove the pairs (2j, 2j+1) with XOR equal to one.
            long q = m/2;
            total = (total-q%MOD*((2*h-1)%MOD)-2*(q%MOD)*((q-1)%MOD))%MOD;
        }
        return (total+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(1000000000000000000L));
    }
}
