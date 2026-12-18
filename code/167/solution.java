class Solver {
    static int advance(int state, int v, int mask) {
        int bit = (state ^ (state >> v)) & 1;
        return ((state << 1) & mask) | bit;
    }

    static long term(int v, long index) {
        // Before 2v+2 the odd terms are v, v+2, ..., 2v+1.
        int ones = (v + 3) / 2;
        if (index == 1) return 2;
        if (index <= ones + 1) return v + 2 * (index - 2);
        if (index == ones + 2) return 2 * v + 2;

        // The only even terms are 2 and 2v+2 (Schmerl and Spiegel).
        int mask = (1 << (v + 1)) - 1;
        int initial = (1 << ones) - 1;
        int state = initial, steps = 0, hits = 0;
        do {
            state = advance(state, v, mask);
            hits += state & 1;
            ++steps;
        } while (state != initial);

        long offset = index - ones - 3;
        long value = 2 * v + 1 + 2L * steps * (offset / hits);
        offset %= hits;
        while (offset >= 0) {
            state = advance(state, v, mask);
            value += 2;
            offset -= state & 1;
        }
        return value;
    }

    public static void main(String[] args) {
        long total = 0;
        for (int v = 5; v <= 21; v += 2) total += term(v, 100_000_000_000L);
        System.out.println(total);
    }
}
