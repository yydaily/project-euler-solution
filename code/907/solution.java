class Solver {
    static final long mod = 1000000007;

    static long[] multiply(long[] a, long[] b) {
        long[] rule = {-1,1,-3,4,-4,5,-3,2};
        long[] t = new long[15];
        for (int i = 0; i < 8; ++i)
            for (int j = 0; j < 8; ++j)
                t[i+j] = (t[i+j] + a[i]*b[j]) % mod;
        for (int k = 14; k >= 8; --k)
            for (int j = 0; j < 8; ++j)
                t[k-8+j] = (t[k-8+j] + rule[j]*t[k] + 4*mod) % mod;
        long[] result = new long[8];
        for (int i = 0; i < 8; ++i) result[i] = t[i];
        return result;
    }

    static long solve(int n) {
        long[] start = {2,6,12,16,22,36,58,82};
        long[] acc = new long[8], x = new long[8];
        acc[0] = x[1] = 1;
        for (int e = n-2; e > 0; e /= 2) {
            if (e % 2 == 1) acc = multiply(acc,x);
            x = multiply(x,x);
        }
        long answer = 0;
        for (int i = 0; i < 8; ++i) answer += acc[i]*start[i];
        return answer % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
