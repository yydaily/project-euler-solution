class Solver {
    public static void main(String[] args) {
        long[] ways = {1};
        long[] old = new long[3];
        for (int row = 1; row <= 8; ++row) {
            // Prepend the new leftmost colour as the least significant ternary digit.
            long[] next = new long[3 * ways.length];
            for (int i = 0; i < next.length; ++i) next[i] = ways[i / 3];
            ways = next;
            for (int stride = 3; stride < ways.length; stride *= 3) {
                for (int start = 0; start < ways.length; start += 3 * stride) {
                    for (int offset = 0; offset < stride; ++offset) {
                        int pos = start + offset, left = offset / (stride / 3);
                        for (int c = 0; c < 3; ++c) old[c] = ways[pos + c * stride];
                        long total = old[0] + old[1] + old[2];
                        // Replace the upper neighbour by the new right neighbour.
                        for (int right = 0; right < 3; ++right) {
                            ways[pos + right * stride] = old[left] + (left == right ? total : old[right]);
                        }
                    }
                }
            }
        }
        long total = 0;
        for (long value : ways) total += value;
        System.out.println(total);
    }
}
