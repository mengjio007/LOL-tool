declare module 'signalsmith-stretch' {
  export interface SignalsmithStretchNode extends AudioNode {
    schedule(options: {
      output?: number;
      active?: boolean;
      input?: number;
      rate?: number;
      semitones?: number;
      tonalityHz?: number;
      formantSemitones?: number;
      formantCompensation?: boolean;
      formantBaseHz?: number;
      loopStart?: number;
      loopEnd?: number;
    }): void;
    start(when?: number): void;
    stop(when?: number): void;
    configure(options: {
      blockMs?: number | null;
      intervalMs?: number;
      splitComputation?: boolean;
      preset?: 'default' | 'cheaper';
    }): void;
    latency(): number;
  }

  export default function SignalsmithStretch(
    audioContext: BaseAudioContext,
    channelOptions?: {
      numberOfInputs?: number;
      numberOfOutputs?: number;
      outputChannelCount?: number[];
    }
  ): Promise<SignalsmithStretchNode>;
}
