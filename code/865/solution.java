class Solver {
    static long solve(int n) {
        final long mod = 998244353;
        int size = n/3;
        long[] inner = new long[size+1], square = new long[size+1], all = new long[size+1];
        inner[0] = all[0] = 1;
        long answer = 0;
        for (int k = 1; k <= size; ++k) {
            for (int j = 0; j < k; ++j)
                square[k-1] = (square[k-1]+inner[j]*inner[k-1-j])%mod;
            long a = 0, b = 0;
            for (int j = 0; j < k; ++j) {
                a = (a+square[j]*inner[k-1-j])%mod;
                b = (b+square[j]*all[k-1-j])%mod;
            }
            inner[k] = 9*a%mod;
            all[k] = 10*b%mod;
            answer = (answer+9*b)%mod;  // No leading zero.
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
