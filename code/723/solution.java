class Solver {
    static long solve(int[] exponents) {
        long first = 1, second = 1, third = 1, squareSum = 1, evenSum = 1;
        for (int bound : exponents) {
            long a = 0, b = 0, c = 0, u = 0, v = 0;
            for (long t = 1; t <= bound + 1; ++t) {
                a += t;
                b += t * t;
                c += t * t * t;
                u += t * (2 * t * t + 1) / 3;
                v += (t * t + 1) / 2;
            }
            first *= a;
            second *= b;
            third *= c;
            squareSum *= u;
            evenSum *= v;
        }
        return 8 * third - 14 * second + 7 * first + 4 * (squareSum - evenSum);
    }

    public static void main(String[] args) {
        System.out.println(solve(new int[]{6, 3, 2, 1, 1, 1, 1, 1}));
    }
}
