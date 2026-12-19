class Solver {
    static final long MOD = 1000000007;

    static long power(long a, int n) {
        long result = 1;
        while (n > 0) {
            if ((n & 1) != 0) result = result*a%MOD;
            a = a*a%MOD;
            n >>= 1;
        }
        return result;
    }

    static long solve(int n) {
        long[] inv = new long[n+1];
        inv[1] = 1;
        long sum = 0;
        for (int k = 2; k <= n; k++) {
            // MOD = q*k+r gives inv(k) = -q*inv(r) modulo MOD.
            inv[k] = MOD-MOD/k*inv[(int)(MOD%k)]%MOD;
            long a = (MOD+1-(long)k*k%MOD)%MOD;
            long factor = inv[k]*inv[k]%MOD;
            long series = a*(MOD+1-power(a,n))%MOD;
            sum = (sum+series*factor)%MOD;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
