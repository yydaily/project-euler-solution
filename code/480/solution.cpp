#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

const int LIMIT = 15;
const std::string PHRASE = "thereisasyetinsufficientdataforameaningfulanswer";

std::vector<int> letters() {
    std::vector<int> freq(26);
    for (char c : PHRASE) freq[c-'a']++;
    return freq;
}

long long count(const std::vector<int>& freq, int slots) {
    // Include the empty suffix, since the prefix itself comes first.
    std::vector<long long> ways(slots+1);
    ways[0] = 1;
    for (int copies : freq) {
        for (int length = slots; length >= 1; length--) {
            long long choose = 1;
            for (int k = 1; k <= copies && k <= length; k++) {
                choose = choose*(length-k+1)/k;
                ways[length] += ways[length-k]*choose;
            }
        }
    }
    long long total = 0;
    for (long long v : ways) total += v;
    return total;
}

long long rankOf(std::string word) {
    std::vector<int> freq = letters();
    long long pos = 0;
    int slots = LIMIT;
    for (char ch : word) {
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

std::string unrank(long long pos) {
    std::vector<int> freq = letters();
    std::string word = "";
    for (int slots = LIMIT-1; slots >= 0; slots--) {
        for (int i = 0; i < 26; i++) {
            if (freq[i] == 0) continue;
            freq[i]--;
            long long size = count(freq, slots);
            if (pos <= size) {
                word += (char)('a'+i);
                if (--pos == 0) return word;
                break;
            }
            pos -= size;
            freq[i]++;
        }
    }
    throw std::out_of_range("position out of range");
}

int main() {
    long long target = rankOf("legionary")+rankOf("calorimeters")-rankOf("annihilate")
                +rankOf("orchestrated")-rankOf("fluttering");
    std::cout << unrank(target) << '\n';
}
