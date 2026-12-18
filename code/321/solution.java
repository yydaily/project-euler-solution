class Solver {
    static long solve(int pairs) {
        // x = n+1. Both increasing Pell orbits have predecessor x=1.
        long a = 2, b = 4, prevA = 1, prevB = 1, total = 0;
        for (int i = 0; i < pairs; ++i) {
            total += a + b - 2;
            long nextA = 6 * a - prevA, nextB = 6 * b - prevB;
            prevA = a;
            prevB = b;
            a = nextA;
            b = nextB;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(20));
    }
}
