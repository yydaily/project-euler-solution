class Solver {
    static int count(int bits) {
        // Count strings without adjacent ones by their last bit.
        int zero = 1, one = 0;
        for (int i = 0; i < bits; ++i) {
            int next = zero + one;
            one = zero;
            zero = next;
        }
        // Removing zero and including 2^bits cancel each other.
        return zero + one;
    }

    public static void main(String[] args) {
        System.out.println(count(30));
    }
}
