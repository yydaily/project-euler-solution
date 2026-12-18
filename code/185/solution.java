class Solver {
    static class Clue {
        final String guess;
        final int matches;

        Clue(String guess, int matches) {
            this.guess = guess;
            this.matches = matches;
        }
    }

    static final Clue[] CLUES = {
        new Clue("5616185650518293", 2),
        new Clue("3847439647293047", 1),
        new Clue("5855462940810587", 3),
        new Clue("9742855507068353", 3),
        new Clue("4296849643607543", 3),
        new Clue("3174248439465858", 1),
        new Clue("4513559094146117", 2),
        new Clue("7890971548908067", 3),
        new Clue("8157356344118483", 1),
        new Clue("2615250744386899", 2),
        new Clue("8690095851526254", 3),
        new Clue("6375711915077050", 1),
        new Clue("6913859173121360", 1),
        new Clue("6442889055042768", 2),
        new Clue("2321386104303845", 0),
        new Clue("2326509471271448", 2),
        new Clue("5251583379644322", 2),
        new Clue("1748270476758276", 3),
        new Clue("4895722652190306", 1),
        new Clue("3041631117224635", 3),
        new Clue("1841236454324589", 3),
        new Clue("2659862637316867", 2),
    };

    static int choose(int n, int k) {
        int result = 1;
        for (int i = 1; i <= k; ++i) result = result * (n - i + 1) / i;
        return result;
    }

    static int[] search(int[] masks, int remaining) {
        if (remaining == 0) return masks;

        // Branch on the clue with the fewest possible sets of matches.
        int best = 1 << 16, chosen = 0, needed = 0, positions = 0;
        for (int j = 0; j < CLUES.length; ++j) {
            if ((remaining & (1 << j)) == 0) continue;
            int need = CLUES[j].matches;
            int possible = 0;
            for (int i = 0; i < masks.length; ++i) {
                int bit = 1 << (CLUES[j].guess.charAt(i) - '0');
                if (masks[i] == bit) --need;
                else if ((masks[i] & bit) != 0) possible |= 1 << i;
            }
            int count = Integer.bitCount(possible);
            if (need < 0 || need > count) return null;
            int cost = choose(count, need);
            if (cost < best) {
                best = cost;
                chosen = j;
                needed = need;
                positions = possible;
                if (best == 1) break;
            }
        }
        return assign(masks, remaining ^ (1 << chosen), CLUES[chosen].guess, positions, needed);
    }

    // Mark each optional position as a match or exclude its guessed digit.
    static int[] assign(int[] masks, int remaining, String guess, int positions, int need) {
        if (positions == 0) return search(masks, remaining);
        int i = Integer.numberOfTrailingZeros(positions);
        int bit = 1 << (guess.charAt(i) - '0');
        int rest = positions & (positions - 1);
        if (need > 0) {
            int[] child = masks.clone();
            child[i] = bit;
            int[] result = assign(child, remaining, guess, rest, need - 1);
            if (result != null) return result;
        }
        if (need < Integer.bitCount(positions)) {
            masks[i] ^= bit;
            return assign(masks, remaining, guess, rest, need);
        }
        return null;
    }

    public static void main(String[] args) {
        int[] masks = new int[16];
        java.util.Arrays.fill(masks, 1023);
        int[] result = search(masks, (1 << CLUES.length) - 1);
        if (result == null) throw new IllegalStateException("No solution");
        for (int mask : result) System.out.print(Integer.numberOfTrailingZeros(mask));
        System.out.println();
    }
}
