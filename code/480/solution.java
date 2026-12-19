class Solver {
    static final int LIMIT = 15;
    static final String PHRASE = "thereisasyetinsufficientdataforameaningfulanswer";

    static int[] letters() {
        int[] freq = new int[26];
        for (char c : PHRASE.toCharArray()) freq[c-'a']++;
        return freq;
    }

    static long count(int[] freq, int slots) {
        // Include the empty suffix, since the prefix itself comes first.
        long[] ways = new long[slots+1];
        ways[0] = 1;
        for (int copies : freq) {
            for (int length = slots; length >= 1; length--) {
                long choose = 1;
                for (int k = 1; k <= copies && k <= length; k++) {
                    choose = choose*(length-k+1)/k;
                    ways[length] += ways[length-k]*choose;
                }
            }
        }
        long total = 0;
        for (long v : ways) total += v;
        return total;
    }

    static long rankOf(String word) {
        int[] freq = letters();
        long pos = 0;
        int slots = LIMIT;
        for (char ch : word.toCharArray()) {
            slots--;
            for (int i = 0; i < ch-'a'; i++) {
                if (freq[i] == 0) continue;
                freq[i]--;
                pos += count(freq, slots);
                freq[i]++;
            }
            freq[ch-'a']--;
            pos++;
        }
        return pos;
    }

    static String unrank(long pos) {
        int[] freq = letters();
        String word = "";
        for (int slots = LIMIT-1; slots >= 0; slots--) {
            for (int i = 0; i < 26; i++) {
                if (freq[i] == 0) continue;
                freq[i]--;
                long size = count(freq, slots);
                if (pos <= size) {
                    word += (char)('a'+i);
                    if (--pos == 0) return word;
                    break;
                }
                pos -= size;
                freq[i]++;
            }
        }
        throw new IllegalArgumentException("position out of range");
    }

    public static void main(String[] args) {
        long target = rankOf("legionary")+rankOf("calorimeters")-rankOf("annihilate")
                    +rankOf("orchestrated")-rankOf("fluttering");
        System.out.println(unrank(target));
    }
}
