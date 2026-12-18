class Solver {
    public static void main(String[] args) {
        long total = 0, singles = 0, pairs = 0, count = 0;
        for (long r = 2; r < 5000; ++r) {
            boolean prime = true;
            for (long d = 2; d * d <= r; ++d) {
                if (r % d == 0) {
                    prime = false;
                    break;
                }
            }
            if (!prime) continue;
            // Sum 2*p*q*r - p*q - p*r - q*r over all earlier pairs.
            total += (2 * r - 1) * pairs - r * (count - 1) * singles;
            pairs += r * singles;
            singles += r;
            ++count;
        }
        System.out.println(total);
    }
}
