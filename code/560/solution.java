class Solver {
    static final long MOD = 1000000007;

    static long power(long x, int k) {
        long result = 1;
        x = (x+MOD)%MOD;
        for (; k > 0; k >>= 1) {
            if ((k&1) != 0) result = result*x%MOD;
            x = x*x%MOD;
        }
        return result;
    }

    static long solve(int n, int k) {
        int[] sg = new int[n/2];
        int index = 1;
        for (int p = 3; p < n; p += 2) {
            if (sg[p/2] != 0) continue;
            ++index;
            for (int i = p/2; i < n/2; i += p)
                if (sg[i] == 0) sg[i] = index;
        }
        int size = 1;
        while (size <= index) size *= 2;
        long[] counts = new long[size];
        counts[0] = (n-1)/2;
        sg[0] = 1;
        for (int g : sg) ++counts[g];

        // A single Walsh transform diagonalizes every XOR convolution.
        for (int step = 1; step < size; step *= 2) {
            for (int i = 0; i < size; i += 2*step) {
                for (int j = i; j < i+step; ++j) {
                    long a = counts[j], b = counts[j+step];
                    counts[j] = a+b;
                    counts[j+step] = a-b;
                }
            }
        }
        long total = 0;
        for (long x : counts) total += power(x,k);
        return total%MOD*power(size, (int)MOD-2)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000, 10000000));
    }
}
