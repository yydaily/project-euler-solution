import java.util.ArrayList;
import java.util.List;

class Solver {
    private static class Candidate {
        final int value, bit;

        Candidate(int value, int bit) {
            this.value = value;
            this.bit = bit;
        }
    }

    private final List<List<Candidate>> byPrefix = new ArrayList<>();
    private final boolean[] usedValue = new boolean[10000];

    private int extend(int prefix, int target, int remaining, int sum) {
        if (remaining == 0)
            return prefix == target ? sum : 0;

        for (Candidate c : byPrefix.get(prefix)) {
            // A value such as 8128 can belong to more than one type.
            if ((remaining & c.bit) == 0 || usedValue[c.value])
                continue;
            usedValue[c.value] = true;
            int result = extend(c.value % 100, target, remaining ^ c.bit, sum + c.value);
            usedValue[c.value] = false;
            if (result != 0)
                return result;
        }
        return 0;
    }

    private int solve() {
        for (int i = 0; i < 100; i++)
            byPrefix.add(new ArrayList<>());
        List<Integer> starts = new ArrayList<>();
        for (int sides = 3; sides <= 8; sides++) {
            for (int n = 1; ; n++) {
                int value = n * ((sides - 2) * n - (sides - 4)) / 2;
                if (value >= 10000)
                    break;
                if (value < 1000 || value % 100 < 10)
                    continue;
                if (sides == 8)
                    starts.add(value);
                else
                    byPrefix.get(value / 100).add(new Candidate(value, 1 << (sides - 3)));
            }
        }

        // Rotate the cycle to start with its octagonal number.
        final int remaining = (1 << 5) - 1; // Types 3 through 7.
        for (int start : starts) {
            usedValue[start] = true;
            int result = extend(start % 100, start / 100, remaining, start);
            usedValue[start] = false;
            if (result != 0)
                return result;
        }
        throw new IllegalStateException("No cycle found");
    }

    public static void main(String[] args) {
        System.out.println(new Solver().solve());
    }
}
