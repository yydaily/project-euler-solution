class Solver {
    static long solve(int n) {
        final long mod = 1234567891;
        long result = n >= 3 ? 2 : 1;  // Only M(3) differs from 1 at odd periods.
        long a = 0, b = 1;
        for (int k = 1; k <= n/2; ++k) {
            long next = (a+b)%mod;
            long factor = k%2 == 0 ? b : (a+next)%mod;
            result = result*factor%mod;
            a = b;
            b = next;
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
