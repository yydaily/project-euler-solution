import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static final int N = 18, W = 9, MASK = (1 << W) - 1;
    record Move(long profile, int mask, int cost, int weight, int minimum) {}
    record State(long profile, int used, int moment, boolean marked) {}
    static final Map<Long, List<Move>> cache = new HashMap<>();

    // Pack the components on the frontier as successive nine-bit masks.
    static long advance(long old, int mask) {
        for (long p = old; p != 0; p >>= W)
            if ((p & mask) == 0) return -1;
        long profile = 0;
        int remaining = mask;
        while (remaining != 0) {
            int group = remaining & -remaining;
            int before;
            do {
                before = group;
                group |= ((group << 1) | (group >> 1)) & mask;
                for (long p = old; p != 0; p >>= W)
                    if ((p & group) != 0) group |= (int) p & mask;
            } while (group != before);
            profile = (profile << W) | group;
            remaining ^= group;
        }
        return profile;
    }

    // Each component needs a contact. Gaps outside all spans must be bridged too.
    static int minimumSize(long profile, int cost) {
        if (profile <= MASK) return cost;
        int covered = 0;
        for (; profile != 0; profile >>= W) {
            int group = (int) profile & MASK;
            ++cost;
            for (int bit = group & -group; bit <= group; bit <<= 1) covered |= bit;
        }
        for (int bit = covered & -covered; bit <= covered; bit <<= 1)
            if ((covered & bit) == 0) ++cost;
        return cost;
    }

    static List<Move> moves(long old) {
        List<Move> result = cache.get(old);
        if (result != null) return result;
        result = new ArrayList<>();
        for (int mask = 1; mask <= MASK; ++mask) {
            long profile = advance(old, mask);
            if (profile < 0) continue;
            int weight = 0;
            for (int x = 0; x < W; ++x)
                if ((mask & (1 << x)) != 0) weight += x;
            int cost = Integer.bitCount(mask);
            result.add(new Move(profile, mask, cost, weight, minimumSize(profile, cost)));
        }
        result.sort((a, b) -> a.minimum - b.minimum);
        cache.put(old, result);
        return result;
    }

    // Top to bottom. Key bit zero records whether the left edge was touched.
    static long rows(boolean symmetric) {
        List<Map<Long, long[]>> dp = new ArrayList<>();
        for (int i = 0; i < N; ++i) dp.add(new HashMap<>());
        dp.get(0).put(0L, new long[]{1});
        long total = 0;
        for (int used = 0; used < N; ++used) {
            for (var entry : dp.get(used).entrySet()) {
                long key = entry.getKey();
                long[] counts = entry.getValue();
                for (Move m : moves(key >> 1)) {
                    if (used + m.minimum > N) break;
                    int size = used + (symmetric ? 2*m.cost - (m.mask & 1) : m.cost);
                    long hit = (key | m.mask) & 1;
                    int shift = symmetric ? 0 : m.weight;
                    if (size < N) {
                        long next = (m.profile << 1) | hit;
                        long[] out = dp.get(size).computeIfAbsent(next,
                                k -> new long[symmetric ? 1 : size * (W - 1) + 1]);
                        for (int s = 0; s < counts.length; ++s) out[s + shift] += counts[s];
                    } else if (size == N && hit != 0 && m.profile <= MASK) {
                        for (int s = 0; s < counts.length; ++s) {
                            int moment = s + shift;
                            if (moment % N == 0 && ((m.mask >> (moment / N)) & 1) != 0)
                                total += counts[s];
                        }
                    }
                }
            }
            dp.get(used).clear();
        }
        return total;
    }

    // Left to right for widths above nine. Mark exactly one support column.
    static long columns() {
        Map<State, Long> dp = new HashMap<>();
        dp.put(new State(0, 0, 0, false), 1L);
        long total = 0;
        for (int x = 0; x < N; ++x) {
            int extra = Math.max(0, W - x);
            Map<State, Long> next = new HashMap<>();
            for (var entry : dp.entrySet()) {
                State a = entry.getKey();
                long ways = entry.getValue();
                for (Move m : moves(a.profile)) {
                    if (a.used + m.minimum > N) break;
                    int size = a.used + m.cost;
                    if (size + extra > N) continue;
                    int s = a.moment + x * m.cost;
                    boolean support = !a.marked && (m.mask & 1) != 0;
                    if (size == N) {
                        if (m.profile <= MASK && (a.marked ? s == 0 : support && s == N*x))
                            total += ways;
                        continue;
                    }
                    // Future columns are contiguous, with at least one cell in each.
                    int r = N - size;
                    int lower = s + r * (x + 1) + extra * (extra - 1) / 2;
                    int upper = s + r * x + r * (r + 1) / 2;
                    if (a.marked ? (lower <= 0 && upper >= 0) : upper >= N * (x + 1))
                        next.merge(new State(m.profile, size, s, a.marked), ways, Long::sum);
                    if (support && lower <= N*x && N*x <= upper)
                        next.merge(new State(m.profile, size, s - N*x, true), ways, Long::sum);
                }
            }
            dp = next;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println((rows(false) + columns() + rows(true)) / 2);
    }
}
