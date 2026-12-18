class Solver {
    public static void main(String[] args) {
        // 10^25 consists of the bits of 5^25 followed by 25 zero bits.
        long n = 1;
        for (int i = 0; i < 25; ++i) n *= 5;

        // For the prefix m, keep f(m) and f(m-1), starting with f(-1) = 0.
        long current = 1, previous = 0;
        for (long bit = Long.highestOneBit(n); bit > 0; bit >>= 1) {
            if ((n & bit) != 0) previous += current;
            else current += previous;
        }
        System.out.println(current + 25 * previous);
    }
}
