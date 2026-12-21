class Solver {
    static int product(int a, int b) {
        int value = 0;
        while (a != 0) {
            if ((a & 1) != 0) value ^= b;
            a >>= 1;
            b <<= 1;
        }
        return value;
    }

    static int extensions(long a, long b, long n) {
        int count = 0;
        while (true) {
            long next = a ^ (b << 1);
            if (next > n) return count;
            ++count;
            a = b;
            b = next;
        }
    }

    static int solve(long n, int m) {
        int side = 1, count = 0;
        while (side * side <= m) side *= 2;
        for (int b = 0; b < side && b <= n; ++b) {
            for (int a = 0; a <= b; ++a) {
                int k = product(a ^ b, a ^ b) ^ (product(a, b) << 1);
                if (k > m) continue;
                ++count;
                if (b >= side/2) count += extensions(a, b, n);
                if (a >= side/2 && a != b) count += extensions(b, a, n);
            }
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000000L, 1000000));
    }
}
