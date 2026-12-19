class Solver {
    static long power(int e, int mod) {
        long x = 10, result = 1;
        while (e > 0) {
            if ((e & 1) != 0) result = result * x % mod;
            x = x * x % mod;
            e >>= 1;
        }
        return result;
    }

    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long solve(int limit) {
        int size = (limit + 1) / 2;
        short[] factor = new short[size];
        int[] order = new int[size];
        for (int p = 3; p * p <= limit; p += 2) {
            if (factor[p / 2] != 0) continue;
            for (int i = p * p / 2; i < size; i += p) factor[i] = (short)p;
        }

        for (int n = 3; n <= limit; n += 2) {
            if (n % 5 == 0) continue;
            int p = factor[n / 2];
            if (p == 0) {
                int r = n - 1;
                for (int m = r; m > 1; ) {
                    int q = m % 2 == 0 ? 2 : factor[m / 2];
                    if (q == 0) q = m;
                    if (power(r / q, n) == 1) r /= q;
                    m /= q;
                }
                order[n / 2] = r;
            } else {
                int m = n / p;
                while (m % p == 0) m /= p;
                if (m == 1) {
                    int r = order[n / p / 2];
                    order[n / 2] = power(r, n) == 1 ? r : r * p;
                } else {
                    int a = order[m / 2], b = order[n / m / 2];
                    order[n / 2] = a / gcd(a, b) * b;
                }
            }
        }
        long sum = 0;
        for (int a = limit; a > 0; a /= 2)
            for (int b = a; b > 0; b /= 5)
                for (int i = 1; i < (b + 1) / 2; ++i) sum += order[i];
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
