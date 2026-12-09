export type Column = {
	key: string;
	label?: string;
	min?: string;
	align?: 'start' | 'end';
	/** Takes the width the other columns leave, rather than sharing it out. */
	grow?: boolean;
	/** Said to a screen reader only: a column of buttons needs no visible heading. */
	hideLabel?: boolean;
};
