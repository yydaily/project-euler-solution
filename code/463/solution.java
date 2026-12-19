class Solver {
    static long solve(long n) {
        long mod = 1000000000;
        long top = 1, total = 0;
        while (top <= n/2) {
            // Reversing the complete block gives every odd number below 2*top.
            total = (total + (top%mod)*(top%mod))%mod;
            top *= 2;
        }
        long count = n-top+1;
        total = (total + count)%mod;
        for (long bit = 1; bit < top; bit *= 2) {
            long ones = count/(2*bit)*bit;
            long tail = count%(2*bit);
            if (tail > bit) ones += tail-bit;
            total = (total + (ones%mod)*(top/bit%mod))%mod;
        }
        return total;
    }

    public static void main(String[] args) {
        long n = 1;
        for (int i = 0; i < 37; i++) n *= 3;
        System.out.printf("%09d%n", solve(n));
    }
}
