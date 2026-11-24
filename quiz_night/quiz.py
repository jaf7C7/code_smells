class QuizNight:
    def __init__(self, entry_fee, prize_share=0.5):
        self.entry_fee = entry_fee
        self.prize_share = prize_share
        self.teams = {}
        self.paid = set()
        self.questions = {}
        self.scores = {}
        self.jokers = {}

    def register_team(self, name, players):
        if name in self.teams:
            raise ValueError(f"Team name taken: {name}")
        self.teams[name] = list(players)
        self.scores[name] = 0

    def pay_entry(self, team):
        self.paid.add(team)

    def unpaid_teams(self):
        return sorted(name for name in self.teams if name not in self.paid)

    def prize_pot(self):
        entries = sum(len(self.teams[team]) for team in self.paid)
        return entries * self.entry_fee * self.prize_share

    def add_question(self, round_number, text, answer):
        self.questions.setdefault(round_number, []).append((text, answer))

    def round_sheet(self, round_number):
        return [f"{number}. {text}" for number, (text, _) in enumerate(self.questions[round_number], start=1)]

    def play_joker(self, team, round_number):
        if team in self.jokers:
            raise ValueError(f"{team} has already played their joker")
        self.jokers[team] = round_number

    def mark_round(self, team, round_number, answers):
        correct = sum(
            1 for (_, expected), given in zip(self.questions[round_number], answers)
            if given.strip().lower() == expected.lower()
        )
        if self.jokers.get(team) == round_number:
            correct *= 2
        self.scores[team] += correct
        return correct

    def standings(self):
        return sorted(self.scores.items(), key=lambda item: (-item[1], item[0]))

    def scoreboard(self):
        lines = []
        position = 0
        previous = None
        for index, (team, score) in enumerate(self.standings(), start=1):
            if score != previous:
                position = index
                previous = score
            lines.append(f"{position}. {team} ({score})")
        return lines
