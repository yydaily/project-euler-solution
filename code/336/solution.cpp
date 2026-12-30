#include <iostream>
#include <algorithm>
#include <string>
#include <vector>

using namespace std;

string maximix(int size, int rank) {
    string letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
    vector<string> arrangements = {string(1, letters[size - 1]) + letters[size - 2]};
    for (int car = size - 3; car >= 0; --car) {
        vector<string> next;
        if (car == 0) {
            // The last suffix reversal leaves the first letter untouched.
            int counts[26]{};
            for (const string& tail : arrangements) counts[tail.back() - 'A'] += size - 2;
            int first = 0;
            while (rank > counts[first]) rank -= counts[first++];
            auto other = [&](const string& s) { return s.back() != letters[first]; };
            arrangements.erase(remove_if(arrangements.begin(), arrangements.end(), other), arrangements.end());
        }
        for (const string& tail : arrangements) {
            // Undo the full reversal, then a proper suffix reversal.
            string rev(tail.rbegin(), tail.rend());
            rev += letters[car];
            for (int i = 1; i + 1 < (int) rev.size(); ++i) {
                string candidate = rev;
                reverse(candidate.begin() + i, candidate.end());
                next.push_back(candidate);
            }
        }
        arrangements.swap(next);
    }
    sort(arrangements.begin(), arrangements.end());
    return arrangements[rank - 1];
}

int main() {
    cout << maximix(11, 2011) << '\n';
}
