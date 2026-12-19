import java.util.HashMap;
import java.util.Map;

class Solver {
    static int extend(int state, int suits) {
        // Read only the old bits, so at most one card of this rank is matched.
        int result = state;
        if ((suits & 1) != 0) result |= (state & 0x5555) << 1;
        if ((suits & 2) != 0) result |= (state & 0x3333) << 2;
        if ((suits & 4) != 0) result |= (state & 0x0F0F) << 4;
        if ((suits & 8) != 0) result |= (state & 0x00FF) << 8;
        return result;
    }

    public static void main(String[] args) {
        // Bit m means suit subset m can be matched to distinct ranks.
        Map<Integer, long[]> dp = new HashMap<>();
        dp.put(1, new long[14]);
        dp.get(1)[0] = 1;
        for (int rank = 0; rank < 13; ++rank) {
            Map<Integer, long[]> next = new HashMap<>();
            for (var entry : dp.entrySet()) {
                long[] ways = entry.getValue();
                for (int suits = 0; suits < 16; ++suits) {
                    int size = Integer.bitCount(suits);
                    int key = extend(entry.getKey(), suits);
                    long[] out = next.computeIfAbsent(key, k -> new long[14]);
                    for (int n = 0; n + size <= 13; ++n) out[n + size] += ways[n];
                }
            }
            dp = next;
        }
        long total = 0;
        for (var entry : dp.entrySet()) {
            if ((entry.getKey() & (1 << 15)) == 0) continue;
            for (int n = 4; n <= 13; ++n) total += entry.getValue()[n];
        }
        System.out.println(total);
    }
}
