class Solver {
    static long power(long a, int e, int p) {
        long v = 1;
        while (e > 0) {
            if (e%2 == 1) v = v*a%p;
            a = a*a%p;
            e /= 2;
        }
        return v;
    }

    static int periodic(int p) {
        int size = (p-1)/5;
        long root = 1;
        for (int b = 2; root == 1; ++b) root = power(b,size,p);
        long[] z = new long[5];
        z[0] = 1;
        int[] next = new int[5];
        for (int i = 1; i < 5; ++i) z[i] = z[i-1]*root%p;
        for (int i = 0; i < 5; ++i) {
            long target = z[i]*power(z[i]+1,size,p)%p;
            while (z[next[i]] != target) ++next[i];
        }
        int answer = 1;
        for (int i = 0; i < 5; ++i) {
            int j = next[i];
            for (int t = 1; t < 5 && j != i; ++t) j = next[j];
            if (j == i) answer += size;
        }
        return answer;
    }

    static long solve(int n) {
        boolean[] composite = new boolean[n+1];
        for (int i = 2; i*i <= n; ++i)
            if (!composite[i])
                for (int j = i*i; j <= n; j += i) composite[j] = true;
        long total = 0;
        for (int p = 11; p <= n; p += 10)
            if (!composite[p]) total += periodic(p);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
