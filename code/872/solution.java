class Solver {
    static long solve() {
        long root = 1, target = 1;
        for (int i = 0; i < 17; ++i) {
            root *= 10;
            target *= 9;
        }
        long sum = root;
        for (long d = root - target; d > 0; ) {
            d &= d - 1;
            sum += target + d;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
